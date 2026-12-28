package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	messages "github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) UpdateMessage(w http.ResponseWriter, req *http.Request) (err error) {
	var (
		id      int64
		fileIDs []int64
	)

	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	if req.PostFormValue("id") != "" {
		messageID, err := strconv.Atoi(req.PostFormValue("id"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeNoID,
				Explain: "invalid id",
			})

			return err
		}

		id = int64(messageID)
	} else {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoID,
			Explain: "empty message id",
		})

		return
	}

	field := func(key string) *string {
		if !req.PostForm.Has(key) {
			return nil
		}

		value := req.PostForm.Get(key)
		return &value
	}

	if req.PostFormValue("file_ids") != "" {
		if err = json.Unmarshal([]byte(req.PostFormValue("file_ids")), &fileIDs); err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongFormat,
				Explain: "cannot parse file_ids",
			})

			return
		}
	}

	return h.updateMessage(req.Context(), w, id, user, field("text"), field("title"), field("name"), fileIDs)
}

func (h *Handler) updateMessage(ctx context.Context, w http.ResponseWriter, messageID int64, user *users.User, text, title, name *string, fileIDs []int64) (err error) {
	if user.ID == users.PublicUserID {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    messages.CodeMessagePublic,
			Explain: "cannot move public message",
		})

		return
	}

	if text == nil && title == nil && name == nil && fileIDs == nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "provide text, title, name or file_ids",
		})

		return nil
	}

	err = h.controller.UpdateMessage(ctx, messageID, text, title, name, fileIDs, user.ID)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    messages.CodeUpdateFailed,
			Explain: "failed to update message",
		})

		return err
	}

	return response.WriteOK(w, messages.UpdateResponse{
		ID:          messageID,
		Description: "updated",
	})
}
