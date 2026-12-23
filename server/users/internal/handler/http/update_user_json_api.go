package http

import (
	"encoding/json"
	"log/slog"
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) UpdateJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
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

	data, ok := req.Context().Value(middleware.RequestContextKey{}).(json.RawMessage)
	if !ok {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeNoBody,
			Explain: "cannot find json request",
		})

		return
	}

	var request users.UpdateRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse json request",
		})

		return
	}

	slog.Debug("update", slog.String("login", *request.Login))

	err = h.controller.UpdateUser(req.Context(), user.ID, request.Login, request.Metadata)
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
