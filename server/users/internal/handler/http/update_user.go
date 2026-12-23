package http

import (
	"log/slog"
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) Update(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "cannot find user",
		})

		return
	}

	if user.ID == users.PublicUserID {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "not authorized",
		})

		return
	}

	var loginParam *string

	login, metadata := req.PostFormValue("login"), req.PostFormValue("metadata")
	if login != "" {
		loginParam = &login
	}

	slog.Debug("update", slog.String("login", login))

	err = h.controller.UpdateUser(req.Context(), user.ID, loginParam, []byte(metadata))
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    users.CodeUpdateFailed,
			Explain: "cannot update user",
		})

		return err
	}

	return response.WriteOK(w, users.UpdateResponse{
		Description: "updated",
	})
}
