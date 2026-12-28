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

	if request.ID <= 0 {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "a positive message id is required",
		})

		return nil
	}

	if request.ParentID < -1 || request.ParentID == request.ID {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "invalid destination parent",
		})

		return nil
	}

	var siblingID int64
	switch {
	case request.NextID > 0 && request.PrevID == 0:
		siblingID = request.NextID
	case request.PrevID > 0 && request.NextID == 0:
		siblingID = request.PrevID
	default:
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "provide exactly one positive sibling id in next or prev",
		})

		return nil
	}

	if siblingID == request.ID || siblingID == request.ParentID {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "the sibling must differ from the message and its parent",
		})

		return nil
	}

	if err := h.controller.ReorderMessage(req.Context(), user.ID, request.ID, request.ParentID, request.NextID, request.PrevID); err != nil {
		httpCode, explain := http.StatusInternalServerError, "failed to reorder message"

		switch status.Code(err) {
		case codes.PermissionDenied:
			httpCode, explain = http.StatusForbidden, "you do not own the sibling message"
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
