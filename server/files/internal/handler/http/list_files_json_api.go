package http

import (
	"encoding/json"
	"net/http"

	files "github.com/bd878/gallery/server/files/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ListFilesJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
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

	var request files.ListFilesRequest
	if err := json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    files.CodeNoRequest,
			Explain: "failed to parse request",
		})

		return err
	}

	userID := user.ID
	private := userID != users.PublicUserID
	if !private && request.UserID != 0 {
		userID = request.UserID
	}

	ascending := private || request.Asc == 1
	list, isLastPage, err := h.controller.ListFiles(req.Context(), userID, request.Limit, request.Offset, ascending, private)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to read files",
		})

		return err
	}

	return response.WriteOK(w, files.ListFilesResponse{
		Files:       files.MapFilesFromProto(files.FileFromProto, list),
		IsLastPage:  isLastPage,
		IsFirstPage: request.Offset == 0,
		Offset:      request.Offset,
		Count:       int32(len(list)),
		Description: "ok",
	})
}
