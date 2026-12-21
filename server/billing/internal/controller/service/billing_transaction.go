package service

import (
	"context"

	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
)

type billingControllerTx struct {
	container di.Container
	Controller
}

func NewBillingControllerTx(container di.Container, controller Controller) billingControllerTx {
	return billingControllerTx{
		container:  container,
		Controller: controller,
	}
}

func (s billingControllerTx) ProceedPayment(ctx context.Context, id, userID int64) error {
	return postgres.WithTx(ctx, s.container, "proceed payment", func(ctx context.Context) error {
		return s.Controller.ProceedPayment(ctx, id, userID)
	})
}
