package http

import (
	"net/http"
	"strconv"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	threads "github.com/bd878/gallery/server/threads/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) PublishThread(w http.ResponseWriter, req *http.Request) (err error) {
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
			Code:    threads.CodeThreadPublic,
			Explain: "can publish thread of a user only",
		})

		return
	}

	values := req.URL.Query()
	if values.Get("id") != "" {
		id, err := strconv.Atoi(values.Get("id"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongFormat,
				Explain: "wrong thread id",
			})

			return err
		}

		return h.publishThread(w, req, user, int64(id))
	}

	response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
		Code:    server.CodeWrongFormat,
		Explain: "no id",
	})

	return
}

func (h *Handler) publishThread(w http.ResponseWriter, req *http.Request, user *users.User, id int64) (err error) {
	err = h.controller.PublishThread(req.Context(), id, user.ID)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    threads.CodePublishFailed,
			Explain: "failed to publish thread",
		})

		return err
	}

	return response.WriteOK(w, threads.PublishResponse{
		ID:          id,
		Description: "public",
	})
}
