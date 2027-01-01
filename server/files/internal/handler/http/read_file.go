package http

import (
	"net/http"
	"strconv"

	api "github.com/bd878/gallery/server/api/files"
	files "github.com/bd878/gallery/server/files/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ReadFile(w http.ResponseWriter, req *http.Request) (err error) {
	var fileID int64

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

	return h.writeFile(w, req, fileID, user.ID, "inline")
}

type fileWriter struct {
	w           http.ResponseWriter
	disposition string
	started     bool
}

func (f *fileWriter) WriteMetadata(file *api.File) error {
	f.w.Header().Set("Content-Disposition", f.disposition+"; filename*=UTF-8''"+file.Name)
	f.w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))

	return nil
}

func (f *fileWriter) Write(data []byte) (int, error) {
	f.started = true
	return f.w.Write(data)
}

func (h *Handler) writeFile(w http.ResponseWriter, req *http.Request, fileID, userID int64, disposition string) error {
	writer := &fileWriter{w: w, disposition: disposition}
	err := h.controller.ReadFileStream(req.Context(), fileID, userID, "", writer)
	if err != nil && !writer.started {
		w.Header().Del("Content-Disposition")
		w.Header().Del("Content-Length")

		response.WriteError(w, fileErrorStatus(err), server.ErrorCode{
			Code:    files.CodeReadFailed,
			Explain: "failed to read file",
		})
	}

	return err
}
