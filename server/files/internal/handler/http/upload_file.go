package http

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"path/filepath"

	files "github.com/bd878/gallery/server/files/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/internal/utils"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) UploadFile(w http.ResponseWriter, req *http.Request) error {
	return h.uploadFile(w, req, 0)
}

func (h *Handler) uploadFile(w http.ResponseWriter, req *http.Request, public int) (err error) {
	var private bool

	if public > 0 {
		private = false
	} else if public == 0 {
		private = true
	} else {
		private = true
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
		private = false
	}

	if err := req.ParseMultipartForm(50 << 20); /* 50 MB */ err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse form",
		})

		return err
	}

	if _, ok := req.MultipartForm.File["file"]; !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    files.CodeNoFile,
			Explain: "file required",
		})

		return errors.New("file required")
	}

	f, fh, err := req.FormFile("file")
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    files.CodeReadFailed,
			Explain: "cannot read file",
		})

		return errors.New("cannot read file")
	}

	defer f.Close()

	fileName := filepath.Base(fh.Filename)
	header, err := io.ReadAll(io.LimitReader(f, 512))
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    files.CodeReadFailed,
			Explain: "cannot read file",
		})

		return err
	}

	mime := http.DetectContentType(header)
	reader := io.MultiReader(bytes.NewReader(header), f)

	id := utils.RandomID()

	err = h.controller.SaveFileStream(req.Context(), reader, int64(id), user.ID, fileName, "" /* description */, private, mime)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    files.CodeSaveFailed,
			Explain: "cannot save file",
		})

		return err
	}

	if req.Referer() != "" {
		http.Redirect(w, req, req.Referer(), http.StatusMovedPermanently)
		return nil
	}

	return response.WriteOK(w, files.UploadResponse{
		ID:          int64(id),
		Name:        fileName,
		Description: "saved",
	})
}
