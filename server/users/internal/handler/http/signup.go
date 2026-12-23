package http

import (
	"log/slog"
	"net/http"
	"time"
	"unicode"

	"github.com/bd878/gallery/server/internal/i18n"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/internal/utils"
	server "github.com/bd878/gallery/server/pkg/model"
	"github.com/bd878/gallery/server/users/internal/controller"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func verifyPassword(password string) (fiveOrMore, twoLetters, oneNumber, oneSpecial bool) {
	if len(password) >= 5 {
		fiveOrMore = true
	}

	var oneLower, oneUpper bool
	for _, c := range password {
		switch {
		case unicode.IsNumber(c):
			oneNumber = true
		case unicode.IsUpper(c):
			oneUpper = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			oneSpecial = true
		case unicode.IsLetter(c):
			oneLower = true
		default:
		}
	}
	twoLetters = oneUpper && oneLower
	return
}

func verifyLogin(login string) (fiveOrMore bool) {
	if len(login) >= 5 {
		fiveOrMore = true
	}
	return
}

func (h *Handler) Signup(w http.ResponseWriter, req *http.Request) (err error) {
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

	slog.Debug("signup",
		slog.String("login", login),
		slog.String("password", password),
	)

	fiveOrMore, _, _, _ := verifyPassword(password)
	if !fiveOrMore {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    users.CodePasswordTooShort,
			Explain: "password is less than 5 symbols",
			Human:   lang.Error(users.CodePasswordTooShort),
		})

		return
	}

	fiveOrMore = verifyLogin(login)
	if !fiveOrMore {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    users.CodeLoginTooShort,
			Explain: "login is less than 5 symbols",
			Human:   lang.Error(users.CodeLoginTooShort),
		})

		return
	}

	id := utils.RandomID()

	var user *users.User
	user, err = h.controller.CreateUser(req.Context(), int64(id), login, password)
	if err != nil {
		switch err {
		case controller.ErrUserExists:
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    users.CodeUserExists,
				Explain: "user exists",
				Human:   lang.Error(users.CodeUserExists),
			})
		default:
			response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
				Code:    users.CodeSignupFailed,
				Explain: "cannot signup user",
				Human:   lang.Error(users.CodeSignupFailed),
			})
		}

		return
	}

	expiresAt, err := time.Parse(time.RFC3339, user.ExpiresAt)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "invalid session expiry",
		})

		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    user.Token,
		Domain:   h.config.CookieDomain,
		Expires:  expiresAt,
		Path:     "/",
		HttpOnly: true,
	})

	return response.WriteOK(w, users.SignupResponse{
		Description: "user signed up",
		ID:          user.ID,
		Token:       user.Token,
		ExpiresAt:   user.ExpiresAt,
	})
}
