package service

import (
	"context"

	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
)

type threadsControllerTx struct {
	container di.Container
	*Controller
}

func NewThreadsControllerTx(container di.Container, controller *Controller) *threadsControllerTx {
	return &threadsControllerTx{
		container:  container,
		Controller: controller,
	}
}

func (s *threadsControllerTx) PublishThread(ctx context.Context, id, userID int64) error {
	return postgres.WithTx(ctx, s.container, "publish thread", func(ctx context.Context) error {
		return s.Controller.PublishThread(ctx, id, userID)
	})
}

func (s *threadsControllerTx) PrivateThread(ctx context.Context, id, userID int64) error {
	return postgres.WithTx(ctx, s.container, "private thread", func(ctx context.Context) error {
		return s.Controller.PrivateThread(ctx, id, userID)
	})
}

func (s *threadsControllerTx) CreateThread(ctx context.Context, id, userID, parentID int64, name, description, title string, private bool) error {
	return postgres.WithTx(ctx, s.container, "create thread", func(ctx context.Context) error {
		return s.Controller.CreateThread(ctx, id, userID, parentID, name, description, title, private)
	})
}

func (s *threadsControllerTx) UpdateThread(ctx context.Context, id, userID int64, name, description, title *string) error {
	return postgres.WithTx(ctx, s.container, "update thread", func(ctx context.Context) error {
		return s.Controller.UpdateThread(ctx, id, userID, name, description, title)
	})
}

func (s *threadsControllerTx) ReorderThread(ctx context.Context, id, userID, parentID, nextID, prevID int64) error {
	return postgres.WithTx(ctx, s.container, "reorder thread", func(ctx context.Context) error {
		return s.Controller.ReorderThread(ctx, id, userID, parentID, nextID, prevID)
	})
}

func (s *threadsControllerTx) PrivateMessages(ctx context.Context, ids []int64, userID int64) error {
	return postgres.WithTx(ctx, s.container, "private messages", func(ctx context.Context) error {
		return s.Controller.PrivateMessages(ctx, ids, userID)
	})
}

func (s *threadsControllerTx) PublishMessages(ctx context.Context, ids []int64, userID int64) error {
	return postgres.WithTx(ctx, s.container, "publish messages", func(ctx context.Context) error {
		return s.Controller.PublishMessages(ctx, ids, userID)
	})
}

func (s *threadsControllerTx) DeleteThread(ctx context.Context, id, userID int64) error {
	return postgres.WithTx(ctx, s.container, "delete thread", func(ctx context.Context) error {
		return s.Controller.DeleteThread(ctx, id, userID)
	})
}

func (s *threadsControllerTx) RestoreThread(ctx context.Context, id, userID int64) error {
	return postgres.WithTx(ctx, s.container, "restore thread", func(ctx context.Context) error {
		return s.Controller.RestoreThread(ctx, id, userID)
	})
}
