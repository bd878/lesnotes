package application

import (
	"context"
	"io"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
)

type filesControllerTx struct {
	container di.Container
}

func NewFilesControllerTx(container di.Container) filesControllerTx {
	return filesControllerTx{container: container}
}

func (s filesControllerTx) ReadBatchFiles(ctx context.Context, userID int64, ids []int64) (map[int64]*files.File, error) {
	var list map[int64]*files.File
	err := postgres.WithTx(ctx, s.container, "read batch files", func(ctx context.Context) (err error) {
		ctrl := di.Get(ctx, "controller").(*Application)

		list, err = ctrl.ReadBatchFiles(ctx, userID, ids)
		return err
	})

	return list, err
}

func (s filesControllerTx) ReadFileMeta(ctx context.Context, id, userID int64, name string) (*files.File, error) {
	var file *files.File
	err := postgres.WithTx(ctx, s.container, "read file metadata", func(ctx context.Context) (err error) {
		ctrl := di.Get(ctx, "controller").(*Application)

		file, err = ctrl.ReadFileMeta(ctx, id, userID, name)
		return err
	})

	return file, err
}

func (s filesControllerTx) ReadFileStream(ctx context.Context, id, userID int64, name string, writer FileWriter) error {
	return postgres.WithTx(ctx, s.container, "stream file", func(ctx context.Context) error {
		ctrl := di.Get(ctx, "controller").(*Application)

		return ctrl.ReadFileStream(ctx, id, userID, name, writer)
	})
}

func (s filesControllerTx) WriteFileStream(ctx context.Context, userID, id int64, private bool, name, description, mime string, reader io.Reader) (int64, error) {
	var size int64
	err := postgres.WithTx(ctx, s.container, "write file", func(ctx context.Context) (err error) {
		ctrl := di.Get(ctx, "controller").(*Application)

		size, err = ctrl.WriteFileStream(ctx, userID, id, private, name, description, mime, reader)
		return err
	})

	return size, err
}

func (s filesControllerTx) ListFiles(ctx context.Context, userID int64, limit, offset int32, ascending, private bool) ([]*files.File, bool, error) {
	var list []*files.File
	var isLastPage bool
	err := postgres.WithTx(ctx, s.container, "list files", func(ctx context.Context) (err error) {
		ctrl := di.Get(ctx, "controller").(*Application)

		list, isLastPage, err = ctrl.ListFiles(ctx, userID, limit, offset, ascending, private)
		return err
	})

	return list, isLastPage, err
}

func (s filesControllerTx) PublishFiles(ctx context.Context, userID int64, ids []int64) error {
	return postgres.WithTx(ctx, s.container, "publish files", func(ctx context.Context) error {
		ctrl := di.Get(ctx, "controller").(*Application)

		return ctrl.PublishFiles(ctx, userID, ids)
	})
}

func (s filesControllerTx) PrivateFiles(ctx context.Context, userID int64, ids []int64) error {
	return postgres.WithTx(ctx, s.container, "make files private", func(ctx context.Context) error {
		ctrl := di.Get(ctx, "controller").(*Application)

		return ctrl.PrivateFiles(ctx, userID, ids)
	})
}

func (s filesControllerTx) DeleteFiles(ctx context.Context, userID int64, ids []int64) error {
	return postgres.WithTx(ctx, s.container, "delete files", func(ctx context.Context) error {
		ctrl := di.Get(ctx, "controller").(*Application)

		return ctrl.DeleteFiles(ctx, userID, ids)
	})
}

func (s filesControllerTx) ReadMessageFiles(ctx context.Context, id int64, userIDs []int64) ([]*files.File, error) {
	var list []*files.File
	err := postgres.WithTx(ctx, s.container, "read message files", func(ctx context.Context) (err error) {
		ctrl := di.Get(ctx, "controller").(*Application)

		list, err = ctrl.ReadMessageFiles(ctx, id, userIDs)
		return err
	})

	return list, err
}
