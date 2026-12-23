package http

import (
	"encoding/json"
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	threadsmodel "github.com/bd878/gallery/server/threads/pkg/model"
	usersmodel "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ReorderThreadJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*usersmodel.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	data, ok := req.Context().Value(middleware.RequestContextKey{}).(json.RawMessage)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoBody,
			Explain: "request required",
		})

		return
	}

	var request threadsmodel.ReorderThreadRequest
	if err := json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    threadsmodel.CodeNoRequest,
			Explain: "failed to parse reorder thread request",
		})

		return err
	}

	err = h.controller.ReorderThread(req.Context(), request.ID, user.ID,
		request.ParentID, request.NextID, request.PrevID)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to reorder thread",
		})

		return err
	}

	return response.WriteOK(w, threadsmodel.ReorderThreadResponse{
		ID:          request.ID,
		Description: "reordered",
	})
}
