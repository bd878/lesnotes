package http

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) Logout(w http.ResponseWriter, req *http.Request) (err error) {
	cookie, err := req.Cookie("token")
	if err != nil || cookie.Value == "" {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    users.CodeBadCookie,
			Explain: "bad cookie",
		})

		return err
	}

	token := cookie.Value

	slog.Debug("logout", slog.String("token", token))

	err = h.controller.LogoutUser(req.Context(), token)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    users.CodeLogoutFailed,
			Explain: "failed to delete token",
		})

		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Domain:   h.config.CookieDomain,
		Expires:  time.Unix(0, 0),
		Path:     "/",
		HttpOnly: true,
	})

	return response.WriteOK(w, users.LogoutResponse{
		Description: "ok",
	})
}
