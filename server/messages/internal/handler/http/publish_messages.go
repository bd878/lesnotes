package http

import (
	"encoding/json"
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	messages "github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) PublishMessages(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	if user.ID == users.PublicUserID {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    messages.CodeMessagePublic,
			Explain: "can publish messages of a user only",
		})

		return
	}

	values := req.URL.Query()

	if values.Get("ids") != "" {
		var ids []int64
		if err := json.Unmarshal([]byte(values.Get("ids")), &ids); err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: "wrong \"ids\" query field format",
			})

			return err
		}

		return h.publishMessages(w, req, user, ids)
	} else {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoID,
			Explain: "ids query param required",
		})

		return
	}
}

func (h *Handler) publishMessages(w http.ResponseWriter, req *http.Request, user *users.User, ids []int64) (err error) {
	err = h.controller.PublishMessages(req.Context(), ids, user.ID)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    messages.CodePublishFailed,
			Explain: "failed to publish messages",
		})

		return
	}

	return response.WriteOK(w, messages.PublishResponse{
		IDs:         ids,
		Description: "published",
	})
}
