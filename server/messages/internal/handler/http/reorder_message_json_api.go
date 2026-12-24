package http

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ReorderMessageJsonAPI(w http.ResponseWriter, req *http.Request) error {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok || user == nil || user.ID == users.PublicUserID {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeNoToken,
			Explain: "a valid session is required to reorder messages",
		})

		return nil
	}

	data, ok := req.Context().Value(middleware.RequestContextKey{}).(json.RawMessage)
	if !ok || len(data) == 0 {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoBody,
			Explain: "request required",
		})

		return nil
	}

	var request model.ReorderRequest
	if err := json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse reorder request",
		})

		return err
	}

	if err := request.Validate(); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: err.Error(),
		})

		return err
	}

	if err := h.controller.ReorderMessage(req.Context(), user.ID, request); err != nil {
		httpCode, explain := http.StatusInternalServerError, "failed to reorder message"

		switch status.Code(err) {
		case codes.NotFound:
			httpCode, explain = http.StatusNotFound, "message or sibling not found"
		case codes.Unavailable:
			httpCode, explain = http.StatusServiceUnavailable, "message reordering unavailable"
		}

		response.WriteError(w, httpCode, server.ErrorCode{
			Code:    model.CodeReorderFailed,
			Explain: explain,
		})

		return err
	}

	return response.WriteOK(w, model.ReorderResponse{
		ID:          request.ID,
		Description: "reordered",
	})
}
