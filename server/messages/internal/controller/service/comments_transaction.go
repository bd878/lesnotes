package service

import (
	"context"

	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
)

type commentsControllerTx struct {
	container di.Container
	CommentsController
}

func NewCommentsControllerTx(container di.Container, controller CommentsController) commentsControllerTx {
	return commentsControllerTx{
		container:          container,
		CommentsController: controller,
	}
}

func (s commentsControllerTx) SendComment(ctx context.Context, id, userID, messageID int64, text string, metadata []byte) error {
	return postgres.WithTx(ctx, s.container, "send comment", func(ctx context.Context) error {
		return s.CommentsController.SendComment(ctx, id, userID, messageID, text, metadata)
	})
}

func (s commentsControllerTx) UpdateComment(ctx context.Context, id, userID int64, text *string) error {
	return postgres.WithTx(ctx, s.container, "update comment", func(ctx context.Context) error {
		return s.CommentsController.UpdateComment(ctx, id, userID, text)
	})
}

func (s commentsControllerTx) DeleteComment(ctx context.Context, id, userID int64) error {
	return postgres.WithTx(ctx, s.container, "delete comment", func(ctx context.Context) error {
		return s.CommentsController.DeleteComment(ctx, id, userID)
	})
}

func (s commentsControllerTx) DeleteMessageComments(ctx context.Context, messageID int64) error {
	return postgres.WithTx(ctx, s.container, "delete message comments", func(ctx context.Context) error {
		return s.CommentsController.DeleteMessageComments(ctx, messageID)
	})
}
