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

func (h *Handler) UpdateThread(w http.ResponseWriter, req *http.Request) (err error) {
	var id int64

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
			Explain: "can update thread of a user only",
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
			Explain: "empty thread id",
		})

		return
	}

	description := req.PostFormValue("description")
	title := req.PostFormValue("title")
	name := req.PostFormValue("name")

	err = h.controller.UpdateThread(req.Context(), id, user.ID, &name, &description, &title)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to update thread",
		})

		return err
	}

	return response.WriteOK(w, threads.UpdateThreadResponse{
		ID:          id,
		Description: "updated",
	})
}
