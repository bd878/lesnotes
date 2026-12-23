package http

import (
	"io"
	"net/http"
	"strconv"

	files "github.com/bd878/gallery/server/files/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ReadFile(w http.ResponseWriter, req *http.Request) (err error) {
	var (
		fileID   int64
		isPublic bool
	)

	if req.PathValue("id") != "" {
		value, err := strconv.Atoi(req.PathValue("id"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: "wrong id param",
			})

			return err
		}

		fileID = int64(value)
	} else {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "name param required",
		})

		return
	}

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

	file, stream, err := h.controller.ReadFileStream(req.Context(), fileID, "", isPublic)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    files.CodeReadFailed,
			Explain: "failed to read file",
		})

		return err
	}

	return writeFile(w, file, stream, "inline")
}

func writeFile(w http.ResponseWriter, file *files.File, stream io.Reader, disposition string) error {
	w.Header().Set("Content-Disposition", disposition+"; filename*=UTF-8''"+file.Name)
	w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))

	n, err := io.Copy(w, stream)
	// Once the first bytes are sent, the HTTP status and body format are fixed.
	if err != nil && n == 0 {
		w.Header().Del("Content-Disposition")
		w.Header().Del("Content-Length")

		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    files.CodeWriteFailed,
			Explain: "failed to write file to response",
		})
	}

	return err
}
