package http

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/files/internal/controller/application"
	"github.com/bd878/gallery/server/files/internal/domain"
)

type Controller interface {
	ReadFileMeta(ctx context.Context, id, userID int64, name string) (file *files.File, err error)
	ReadFileStream(ctx context.Context, id, userID int64, name string, writer application.FileWriter) (err error)
	WriteFileStream(ctx context.Context, userID, id int64, private bool, name, description, mime string, reader io.Reader) (size int64, err error)
	ListFiles(ctx context.Context, userID int64, limit, offset int32, ascending, private bool) (list []*files.File, isLastPage bool, err error)
	PublishFiles(ctx context.Context, userID int64, ids []int64) (err error)
	PrivateFiles(ctx context.Context, userID int64, ids []int64) (err error)
	DeleteFiles(ctx context.Context, userID int64, ids []int64) (err error)
}

type Handler struct {
	controller Controller
}

func New(controller Controller) *Handler {
	return &Handler{controller}
}

func (h *Handler) GetStatus(w http.ResponseWriter, _ *http.Request) error {
	if _, err := io.WriteString(w, "ok\n"); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return err
	}

	return nil
}

func fileErrorStatus(err error) int {
	if errors.Is(err, domain.ErrFileNotFound) {
		return http.StatusNotFound
	}

	return http.StatusInternalServerError
}
