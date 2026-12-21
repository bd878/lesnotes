package service

import (
	"context"

	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
)

type usersControllerTx struct {
	container di.Container
	Controller
}

func NewUsersControllerTx(container di.Container, controller Controller) usersControllerTx {
	return usersControllerTx{
		container:  container,
		Controller: controller,
	}
}

func (s usersControllerTx) DeleteUser(ctx context.Context, id int64) error {
	return postgres.WithTx(ctx, s.container, "delete user", func(ctx context.Context) error {
		return s.Controller.DeleteUser(ctx, id)
	})
}
