package application

import (
	"context"
	"errors"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bd878/gallery/server/api/files"
)

var ErrFileNotFound = errors.New("file not found")

type filesControllerTx struct {
	pool          *pgxpool.Pool
	newController func(pgx.Tx) *Application
}

func NewFilesControllerTx(pool *pgxpool.Pool, newController func(pgx.Tx) *Application) filesControllerTx {
	return filesControllerTx{pool: pool, newController: newController}
}

func (s filesControllerTx) withTx(ctx context.Context, run func(*Application) error) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return run(s.newController(tx))
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrFileNotFound
	}

	return err
}

func (s filesControllerTx) ReadBatchFiles(ctx context.Context, userID int64, ids []int64) (map[int64]*files.File, error) {
	var list map[int64]*files.File
	err := s.withTx(ctx, func(ctrl *Application) (err error) {
		list, err = ctrl.ReadBatchFiles(ctx, userID, ids)
		return err
	})

	return list, err
}

func (s filesControllerTx) ReadFile(ctx context.Context, id, userID int64, name string) (*files.File, error) {
	var file *files.File
	err := s.withTx(ctx, func(ctrl *Application) (err error) {
		file, err = ctrl.ReadFile(ctx, id, userID, name)
		return err
	})

	return file, err
}

func (s filesControllerTx) ReadFileStream(ctx context.Context, id, userID int64, name string, writer FileWriter) error {
	return s.withTx(ctx, func(ctrl *Application) error {
		return ctrl.ReadFileStream(ctx, id, userID, name, writer)
	})
}

func (s filesControllerTx) WriteFileStream(ctx context.Context, userID, id int64, private bool, name, description, mime string, reader io.Reader) (int64, error) {
	var size int64
	err := s.withTx(ctx, func(ctrl *Application) (err error) {
		size, err = ctrl.WriteFileStream(ctx, userID, id, private, name, description, mime, reader)
		return err
	})

	return size, err
}

func (s filesControllerTx) ListFiles(ctx context.Context, userID int64, limit, offset int32, ascending, private bool) ([]*files.File, bool, error) {
	var list []*files.File
	var isLastPage bool
	err := s.withTx(ctx, func(ctrl *Application) (err error) {
		list, isLastPage, err = ctrl.ListFiles(ctx, userID, limit, offset, ascending, private)
		return err
	})

	return list, isLastPage, err
}

func (s filesControllerTx) PublishFiles(ctx context.Context, userID int64, ids []int64) error {
	return s.withTx(ctx, func(ctrl *Application) error {
		return ctrl.PublishFiles(ctx, userID, ids)
	})
}

func (s filesControllerTx) PrivateFiles(ctx context.Context, userID int64, ids []int64) error {
	return s.withTx(ctx, func(ctrl *Application) error {
		return ctrl.PrivateFiles(ctx, userID, ids)
	})
}

func (s filesControllerTx) DeleteFiles(ctx context.Context, userID int64, ids []int64) error {
	return s.withTx(ctx, func(ctrl *Application) error {
		return ctrl.DeleteFiles(ctx, userID, ids)
	})
}

func (s filesControllerTx) ReadMessageFiles(ctx context.Context, id int64, userIDs []int64) ([]*files.File, error) {
	var list []*files.File
	err := s.withTx(ctx, func(ctrl *Application) (err error) {
		list, err = ctrl.ReadMessageFiles(ctx, id, userIDs)
		return err
	})

	return list, err
}
