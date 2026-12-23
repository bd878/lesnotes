package http

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/bd878/gallery/server/internal/i18n"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/internal/utils"
	server "github.com/bd878/gallery/server/pkg/model"
	"github.com/bd878/gallery/server/users/internal/controller"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) SignupJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	var data []byte

	lang, ok := req.Context().Value(middleware.LangContextKey{}).(i18n.LangCode)
	if !ok {
		lang = i18n.LangEn
	}

	slog.Debug("signup", slog.String("lang", lang.String()))

	data, err = io.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse request",
			Human:   lang.Error(server.CodeWrongFormat),
		})

		return
	}

	var request users.SignupRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse signup request",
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

	fiveOrMore, _, _, _ := verifyPassword(request.Password)
	if !fiveOrMore {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    users.CodePasswordTooShort,
			Explain: "password is less than 5 symbols",
			Human:   lang.Error(users.CodePasswordTooShort),
		})

		return
	}

	id := utils.RandomID()

	var user *users.User
	user, err = h.controller.CreateUser(req.Context(), int64(id), request.Login, request.Password)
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

	return response.WriteOK(w, users.SignupResponse{
		Description: "user signed up",
		ID:          user.ID,
		Token:       user.Token,
		ExpiresAt:   user.ExpiresAt,
	})
}
