package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/messages/internal/controller"
	messages "github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ReadMessages(w http.ResponseWriter, req *http.Request) (err error) {
	var (
		limit, offset, order int
		threadID, messageID  int64
		ids                  []int64
		name                 string
	)

	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	values := req.URL.Query()

	if values.Has("limit") {
		limit, err = strconv.Atoi(values.Get("limit"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: fmt.Sprintf("wrong \"%s\" query param", "limit"),
			})

			return
		}

		if values.Has("offset") {
			offset, err = strconv.Atoi(values.Get("offset"))
			if err != nil {
				response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
					Code:    server.CodeWrongQuery,
					Explain: fmt.Sprintf("wrong \"%s\" query param", "offset"),
				})

				return
			}
		}
	}

	if values.Has("id") {
		id, err := strconv.Atoi(values.Get("id"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeNoID,
				Explain: "invalid message id",
			})

			return err
		}

		messageID = int64(id)
	}

	name = values.Get("name")

	if values.Get("thread") != "" {
		id, err := strconv.Atoi(values.Get("thread"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeNoID,
				Explain: "invalid thread",
			})

			return err
		}

		threadID = int64(id)
	} else {
		threadID = -1
	}

	if values.Has("asc") {
		order, err = strconv.Atoi(values.Get("asc"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: fmt.Sprintf("wrong \"%s\" query param", "asc"),
			})

			return
		}
	}

	if values.Get("ids") != "" {
		if err := json.Unmarshal([]byte(values.Get("ids")), &ids); err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: "wrong \"ids\" query field format",
			})

			return err
		}
	}

	// TODO: refactor
	if values.Get("user") != "" {
		id, err := strconv.Atoi(values.Get("user"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeNoID,
				Explain: "invalid user",
			})

			return err
		}

		// read public messages only
		return h.readMessageOrMessages(req.Context(), w, int64(id), limit, offset, messageID, threadID, name, order, true)
	} else if len(ids) > 0 {
		// read batch messages by given ids
		return h.readBatchMessages(req.Context(), w, user.ID, ids)
	} else if user.ID == users.PublicUserID {
		// read public messages
		return h.readMessageOrMessages(req.Context(), w, user.ID, limit, offset, messageID, threadID, name, order, true)
	} else {
		// read private messages
		return h.readMessageOrMessages(req.Context(), w, user.ID, limit, offset, messageID, threadID, name, order, false)
	}
}

func (h *Handler) readBatchMessages(ctx context.Context, w http.ResponseWriter, userID int64, ids []int64) (err error) {
	slog.Debug("read batch messages", slog.Int64("user_id", userID), slog.String("ids", fmt.Sprintf("%v", ids)))

	list, err := h.controller.ReadBatchMessages(ctx, userID, ids)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeReadFailed,
			Explain: "failed to read batch messages",
		})

		return err
	}

	return response.WriteOK(w, messages.ReadResponse{
		Messages: list,
	})
}

func (h *Handler) readMessageOrMessages(ctx context.Context, w http.ResponseWriter, userID int64,
	limit, offset int, messageID, threadID int64, name string, order int, publicOnly bool,
) (err error) {
	var ascending bool

	if userID == users.PublicUserID && messageID == 0 && name == "" && threadID == 0 {
		response.WriteError(w, http.StatusForbidden, server.ErrorCode{
			Code:    messages.CodeMessagePublic,
			Explain: "can not list public messages",
		})

		return
	}

	switch order {
	case 0:
		ascending = false
	case 1:
		ascending = true
	default:
		ascending = true
	}

	if messageID != 0 && threadID != -1 && limit == 0 {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongQuery,
			Explain: "both id and thread params are given,but limit is not set",
		})

		return
	}

	if name != "" && threadID != -1 {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongQuery,
			Explain: "both name and thread params are given",
		})

		return
	}

	if messageID != 0 && name != "" {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongQuery,
			Explain: "both id and name params are given",
		})

		return
	}

	if (name != "") && (limit > 0 || offset > 0) {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongQuery,
			Explain: "both id/name and limit/offset params given",
		})

		return
	}

	if messageID != 0 && limit == 0 {
		// read one message
		return h.readMessage(ctx, w, userID, messageID, "", publicOnly)
	} else if name != "" && limit == 0 {
		// read one message by name
		return h.readMessage(ctx, w, userID, 0, name, publicOnly)
	} else if threadID != -1 && messageID == 0 {
		// read thread messages
		return h.readChildren(ctx, w, userID, threadID, int32(limit), int32(offset), publicOnly)
	} else {
		// read all messages
		return h.readMessages(ctx, w, userID, int32(limit), int32(offset), ascending, publicOnly)
	}
}

func (h *Handler) readMessage(ctx context.Context, w http.ResponseWriter, userID, messageID int64, name string, publicOnly bool) (err error) {
	slog.Debug("read message", slog.Int64("user_id", userID), slog.Int64("message_id", messageID), slog.String("name", name), slog.Bool("public", publicOnly))

	message, err := h.controller.ReadMessage(ctx, messageID, name, []int64{userID, users.PublicUserID}, publicOnly)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    messages.CodeReadFailed,
			Explain: "failed to read a message",
		})

		return err
	}

	if message.Private && publicOnly {
		response.WriteError(w, http.StatusForbidden, server.ErrorCode{
			Code:    messages.CodeReadFailed,
			Explain: "cannot read private message",
		})

		return
	}

	if message.UserID == users.PublicUserID {
		message.UserID = 0
	}

	return response.WriteOK(w, messages.ReadResponse{
		Messages: []*messages.Message{message},
	})
}

func filterPublicMessages(list []*messages.Message) (filtered []*messages.Message) {
	filtered = make([]*messages.Message, 0, len(list))
	for _, message := range list {
		if !message.Private {
			filtered = append(filtered, message)
		}
	}
	return
}

func (h *Handler) readChildren(ctx context.Context, w http.ResponseWriter, ownerID, parentID int64, limit, offset int32, publicOnly bool) error {
	viewerID := ownerID
	if publicOnly {
		viewerID = users.PublicUserID
	}

	list, err := h.controller.ReadChildren(ctx, viewerID, ownerID, parentID, limit, offset)
	if err != nil {
		httpCode, explain := http.StatusInternalServerError, "failed to read children"
		if errors.Is(err, controller.ErrPrivateThread) || status.Code(err) == codes.NotFound {
			httpCode, explain = http.StatusNotFound, "parent message not found"
		}

		response.WriteError(w, httpCode, server.ErrorCode{
			Code:    server.CodeReadFailed,
			Explain: explain,
		})

		return err
	}

	return response.WriteOK(w, messages.ReadResponse{
		ThreadID:    &parentID,
		Messages:    list.Messages,
		IsLastPage:  &list.IsLastPage,
		IsFirstPage: &list.IsFirstPage,
		Count:       &list.Count,
		Offset:      &list.Offset,
		Total:       &list.Total,
	})
}

func (h *Handler) readMessages(ctx context.Context, w http.ResponseWriter, userID int64, limit, offset int32, ascending, publicOnly bool) (err error) {
	slog.Debug("read messages", slog.Int64("user_id", userID), slog.Int("limit", int(limit)), slog.Int("offset", int(offset)), slog.Bool("ascending", ascending), slog.Bool("public", publicOnly))

	list, err := h.controller.ReadMessages(ctx, userID, limit, offset, ascending)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to read all messages",
		})

		return err
	}

	if publicOnly {
		list.Messages = filterPublicMessages(list.Messages)
	}

	return response.WriteOK(w, messages.ReadResponse{
		Messages:    list.Messages,
		IsLastPage:  &list.IsLastPage,
		IsFirstPage: &list.IsFirstPage,
		Count:       &list.Count,
		Offset:      &list.Offset,
		Total:       &list.Total,
	})
}
