package middleware

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
)

type RequestContextKey struct{}

func TokenAuthBuilder(users UsersGateway, sessions SessionsGateway, publicUserID int64) MiddlewareFunc {
	return func(next Handler) Handler {
		b := &authBuilder{users: users, sessions: sessions, publicUserID: publicUserID, next: next}
		return handler(b.handleToken)
	}
}

func (b *authBuilder) handleToken(w http.ResponseWriter, req *http.Request) error {
	if strings.Contains(req.Header.Get("Content-Type"), "multipart/form-data") {
		return b.handleMultipartFormData(w, req)
	}

	data, err := io.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to read body",
		})

		return err
	}

	var request server.ServerRequest
	if err := json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse request",
		})

		return err
	}

	req = req.WithContext(context.WithValue(req.Context(), RequestContextKey{}, request.Request))

	return b.withPublicFallback(w, req, request.Token)
}

func (b *authBuilder) handleMultipartFormData(w http.ResponseWriter, req *http.Request) error {
	user, err := b.restoreAuthorizedUser(req.Context(), req.URL.Query().Get("token"))
	if err == ErrNoSession {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeNoToken,
			Explain: "token not found",
		})

		return err
	}

	return b.withUser(w, req, user, err)
}
