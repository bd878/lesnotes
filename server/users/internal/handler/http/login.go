package http

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/bd878/gallery/server/internal/i18n"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	"github.com/bd878/gallery/server/users/internal/controller"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) Login(w http.ResponseWriter, req *http.Request) (err error) {
	var login, password string

	lang, ok := req.Context().Value(middleware.LangContextKey{}).(i18n.LangCode)
	if !ok {
		lang = i18n.LangEn
	}

	err = req.ParseMultipartForm(1024 /* 1 KB */)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoForm,
			Explain: "failed to parse form",
			Human:   lang.Error(server.CodeNoForm),
		})

		return
	}

	slog.Debug("login", slog.String("lang", lang.String()))

	login, password = req.PostFormValue("login"), req.PostFormValue("password")

	if login == "" {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    users.CodeNoLogin,
			Explain: "login required",
			Human:   lang.Error(users.CodeNoLogin),
		})

		return
	}

	if password == "" {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    users.CodeNoPassword,
			Explain: "password required",
			Human:   lang.Error(users.CodeNoPassword),
		})

		return
	}

	session, err := h.controller.LoginUser(req.Context(), login, password)
	switch err {
	case controller.ErrUserNotFound:
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "no login,password pair",
			Human:   lang.Error(server.CodeNoUser),
		})

		return err

	case controller.ErrWrongPassword:
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeWrongPassword,
			Explain: "wrong password",
			Human:   lang.Error(server.CodeWrongPassword),
		})

		return err

	case nil:
		expiresAt, err := time.Parse(time.RFC3339, session.ExpiresAt)
		if err != nil {
			response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
				Code:    server.CodeWrongFormat,
				Explain: "invalid session expiry",
			})

			return err
		}

		// attach session to response
		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    session.Token,
			Domain:   h.config.CookieDomain,
			Expires:  expiresAt,
			Path:     "/",
			HttpOnly: true,
		})

	default:
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "cannot get user",
			Human:   lang.Error(server.CodeNoUser),
		})

		return err
	}

	return response.WriteOK(w, users.LoginResponse{
		Token:     session.Token,
		ExpiresAt: session.ExpiresAt,
	})
}
