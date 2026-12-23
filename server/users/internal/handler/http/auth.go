package http

import (
	"net/http"
	"time"

	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	"github.com/bd878/gallery/server/users/internal/controller"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) Auth(w http.ResponseWriter, req *http.Request) (err error) {
	cookie, err := req.Cookie("token")
	if err != nil || cookie.Value == "" {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeNoToken,
			Explain: "no token",
		})

		return err
	}

	_, err = h.controller.AuthUser(req.Context(), cookie.Value)
	if err == controller.ErrTokenExpired {
		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    "",
			Domain:   h.config.CookieDomain,
			Expires:  time.Unix(0, 0),
			Path:     "/",
			HttpOnly: true,
		})
	}

	return writeAuthResult(w, err)
}

func writeAuthResult(w http.ResponseWriter, err error) error {
	switch err {
	case nil:
		return response.WriteOK(w, users.AuthResponse{Expired: false})

	case controller.ErrTokenExpired:
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeTokenExpired,
			Explain: "token expired",
		})

	case controller.ErrInvalidToken:
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeWrongToken,
			Explain: "invalid token",
		})

	case controller.ErrUserNotFound:
		response.WriteError(w, http.StatusNotFound, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user not found",
		})

	default:
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeReadFailed,
			Explain: "failed to verify session",
		})
	}

	return err
}
