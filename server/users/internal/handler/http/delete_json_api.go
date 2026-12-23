package http

import (
	"encoding/json"
	"errors"
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) DeleteJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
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
			Code:    server.CodeNoUser,
			Explain: "not authorized",
		})

		return
	}

	data, ok := req.Context().Value(middleware.RequestContextKey{}).(json.RawMessage)
	if !ok {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeNoBody,
			Explain: "cannot find json request",
		})

		return nil
	}

	var request users.DeleteMeRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse json request",
		})

		return err
	}

	if request.Login == "" {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    users.CodeNoLogin,
			Explain: "no login",
		})

		return errors.New("cannot get login from request")
	}

	err = h.controller.DeleteUser(req.Context(), int64(user.ID))
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    users.CodeDeleteFailed,
			Explain: "cannot delete user",
		})

		return err
	}

	return response.WriteOK(w, users.DeleteMeResponse{
		Description: "deleted",
	})
}
