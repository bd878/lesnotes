package http

import (
	"context"
	"net/http"
	"strconv"

	"log/slog"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	messages "github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ReadMessage(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	values := req.URL.Query()

	var messageID int64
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

	name := values.Get("name")

	if values.Has("parent") {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongQuery,
			Explain: "use /messages/v2/read_tree to list children",
		})

		return nil
	}

	return h.readMessage(req.Context(), w, user.ID, messageID, name)
}

func (h *Handler) readMessage(ctx context.Context, w http.ResponseWriter, userID, messageID int64, name string) (err error) {
	if (messageID == 0) == (name == "") {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongQuery,
			Explain: "provide exactly one of id or name",
		})

		return
	}

	slog.Debug("read message", slog.Int64("user_id", userID), slog.Int64("message_id", messageID), slog.String("name", name))

	message, err := h.controller.ReadMessage(ctx, messageID, name, userID)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    messages.CodeReadFailed,
			Explain: "failed to read a message",
		})

		return err
	}

	if message.Private && (userID == users.PublicUserID || message.UserID != userID) {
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
