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

func (h *Handler) ListThreadsJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	_, ok := req.Context().Value(middleware.UserContextKey{}).(*usersmodel.User)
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

	var request threadsmodel.ListThreadsRequest
	if err := json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    threadsmodel.CodeNoRequest,
			Explain: "failed to parse list threads request",
		})

		return err
	}

	// TODO: userID from token user.ID, not from request
	list, isLastPage, err := h.controller.ListThreads(req.Context(), request.UserID, request.ParentID,
		request.Limit, request.Offset, request.Asc)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to list threads",
		})

		return err
	}

	return response.WriteOK(w, threadsmodel.ListThreadsResponse{
		List:       list,
		IsLastPage: isLastPage,
		Count:      int32(len(list)),
	})
}
