package http

import (
	"context"
	"encoding/json"
	"net/http"

	files "github.com/bd878/gallery/server/files/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ReadFileMetaJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	var isPublic bool

	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	if user.ID == users.PublicUserID {
		isPublic = true
	} else {
		isPublic = false
	}

	data, ok := req.Context().Value(middleware.RequestContextKey{}).(json.RawMessage)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoBody,
			Explain: "request required",
		})

		return
	}

	var request files.ReadFileMetaRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse request",
		})

		return
	}

	if request.ID == 0 {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoID,
			Explain: "empty id",
		})

		return
	}

	return h.readFileMeta(req.Context(), w, user.ID, request.ID, isPublic)
}

func (h *Handler) readFileMeta(ctx context.Context, w http.ResponseWriter, userID, id int64, public bool) (err error) {
	file, err := h.controller.ReadFileMeta(ctx, id, userID, public)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    files.CodeNoFile,
			Explain: "failed to read file meta",
		})

		return err
	}

	return response.WriteOK(w, files.ReadFileMetaResponse{
		File: file,
	})
}
