package service

import (
	"context"

	"github.com/bd878/gallery/server/search/pkg/model"
)

type MessagesRepository interface {
	SearchUserMessages(ctx context.Context, userID int64, substr string, public int32) ([]*model.Message, error)
	SearchSubtree(ctx context.Context, userID int64, substr string, parentID int64, name string, public int32) ([]*model.Message, error)
}

type Controller struct {
	messages MessagesRepository
}

func New(messages MessagesRepository) Controller {
	return Controller{messages: messages}
}

func (s Controller) SearchMessages(ctx context.Context, userID int64, substr string, parentID int64, name string, public int32) ([]*model.Message, error) {
	if parentID != 0 || name != "" {
		return s.messages.SearchSubtree(ctx, userID, substr, parentID, name, public)
	}

	return s.messages.SearchUserMessages(ctx, userID, substr, public)
}
