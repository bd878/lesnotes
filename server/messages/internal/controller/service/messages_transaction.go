package service

import (
	"context"

	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
	"github.com/bd878/gallery/server/messages/pkg/model"
)

type messagesControllerTx struct {
	container di.Container
	MessagesController
}

func NewMessagesControllerTx(container di.Container, controller MessagesController) messagesControllerTx {
	return messagesControllerTx{
		container:          container,
		MessagesController: controller,
	}
}

func (s messagesControllerTx) SaveMessage(ctx context.Context, id int64, text, title string, fileIDs []int64, parentID, userID int64, private bool, name string) (*model.Message, error) {
	var message *model.Message
	err := postgres.WithTx(ctx, s.container, "save message", func(ctx context.Context) (err error) {
		message, err = s.MessagesController.SaveMessage(ctx, id, text, title, fileIDs, parentID, userID, private, name)
		return err
	})
	return message, err
}

func (s messagesControllerTx) DeleteUserMessages(ctx context.Context, userID int64) error {
	return postgres.WithTx(ctx, s.container, "delete user messages", func(ctx context.Context) error {
		return s.MessagesController.DeleteUserMessages(ctx, userID)
	})
}

func (s messagesControllerTx) DeleteMessages(ctx context.Context, ids []int64, userID int64) error {
	return postgres.WithTx(ctx, s.container, "delete messages", func(ctx context.Context) error {
		return s.MessagesController.DeleteMessages(ctx, ids, userID)
	})
}

func (s messagesControllerTx) RestoreMessage(ctx context.Context, id, userID int64) error {
	return postgres.WithTx(ctx, s.container, "restore message", func(ctx context.Context) error {
		return s.MessagesController.RestoreMessage(ctx, id, userID)
	})
}

func (s messagesControllerTx) PublishMessages(ctx context.Context, ids []int64, userID int64) error {
	return postgres.WithTx(ctx, s.container, "publish message", func(ctx context.Context) error {
		return s.MessagesController.PublishMessages(ctx, ids, userID)
	})
}

func (s messagesControllerTx) PrivateMessages(ctx context.Context, ids []int64, userID int64) error {
	return postgres.WithTx(ctx, s.container, "private message", func(ctx context.Context) error {
		return s.MessagesController.PrivateMessages(ctx, ids, userID)
	})
}

func (s messagesControllerTx) ReorderMessage(ctx context.Context, userID, id, parentID, nextID, prevID int64) error {
	return postgres.WithTx(ctx, s.container, "reorder message", func(ctx context.Context) error {
		return s.MessagesController.ReorderMessage(ctx, userID, id, parentID, nextID, prevID)
	})
}

func (s messagesControllerTx) UpdateMessage(ctx context.Context, id int64, text, title, name *string, fileIDs []int64, userID int64) error {
	return postgres.WithTx(ctx, s.container, "update message", func(ctx context.Context) error {
		return s.MessagesController.UpdateMessage(ctx, id, text, title, name, fileIDs, userID)
	})
}
