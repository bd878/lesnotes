package http

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/bd878/gallery/server/internal/i18n"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	"github.com/bd878/gallery/server/users/internal/controller"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) LoginJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	lang, ok := req.Context().Value(middleware.LangContextKey{}).(i18n.LangCode)
	if !ok {
		lang = i18n.LangEn
	}

	data, err := io.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse request",
			Human:   lang.Error(server.CodeWrongFormat),
		})

		return err
	}

	slog.Debug("login", slog.String("lang", lang.String()))

	var request users.LoginRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse login request",
			Human:   lang.Error(server.CodeWrongFormat),
		})

		return
	}

	if request.Login == "" {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    users.CodeNoLogin,
			Explain: "no login",
			Human:   lang.Error(users.CodeNoLogin),
		})

		return
	}

	if request.Password == "" {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    users.CodeNoPassword,
			Explain: "no password",
			Human:   lang.Error(users.CodeNoPassword),
		})

		return
	}

	session, err := h.controller.LoginUser(req.Context(), request.Login, request.Password)
	switch err {
	case controller.ErrUserNotFound:
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "no user,password pair",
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
		return response.WriteOK(w, users.LoginResponse{
			Token:     session.Token,
			ExpiresAt: session.ExpiresAt,
		})

	default:
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "cannot get user",
			Human:   lang.Error(server.CodeNoUser),
		})

		return err
	}
}
