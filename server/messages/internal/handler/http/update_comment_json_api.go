package http

import (
	"encoding/json"
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) UpdateCommentJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	data, ok := req.Context().Value(middleware.RequestContextKey{}).(json.RawMessage)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoBody,
			Explain: "request required",
		})

		return
	}

	var request model.UpdateCommentRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse message",
		})

		return
	}

	if request.ID == 0 {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoID,
			Explain: "empty comment id",
		})

		return nil
	}

	if user.ID == users.PublicUserID {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    model.CodeUpdateFailed,
			Explain: "public user cannot update comment",
		})

		return
	}

	if request.Text == nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    model.CodeUpdateFailed,
			Explain: "text is empty",
		})

		return
	}

	err = h.commentsController.UpdateComment(req.Context(), request.ID, user.ID, request.Text)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    model.CodeUpdateFailed,
			Explain: "failed to update comment",
		})

		return err
	}

	return response.WriteOK(w, model.UpdateCommentResponse{
		Description: "updated",
	})
}
