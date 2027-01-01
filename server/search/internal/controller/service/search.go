package service

import (
	"context"
	"log/slog"

	"github.com/bd878/gallery/server/api/search"
	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/search/pkg/model"
)

type Controller struct {
	client search.SearchClient
}

func New(container di.Container) Controller {
	client := container.Get("searchClient").(search.SearchClient)

	return Controller{
		client: client,
	}
}

func (s Controller) SaveMessage(ctx context.Context, id, userID, parentID int64, name, title, text string, private, childrenPrivate bool, createdAt, updatedAt string) (err error) {
	slog.Debug("save search message",
		slog.Int64("id", id),
		slog.Int64("user_id", userID),
		slog.String("name", name),
		slog.String("title", title),
		slog.String("text", text),
		slog.Bool("private", private),
	)

	_, err = s.client.SaveMessage(ctx, &search.SaveMessageRequest{
		Id:              id,
		ParentId:        parentID,
		ChildrenPrivate: childrenPrivate,
		Text:            text,
		Title:           title,
		Name:            name,
		UserId:          userID,
		Private:         private,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	})

	return
}

func (s Controller) DeleteMessage(ctx context.Context, id, userID int64) (err error) {
	slog.Debug("delete search message", slog.Int64("id", id), slog.Int64("user_id", userID))

	_, err = s.client.DeleteMessage(ctx, &search.DeleteMessageRequest{
		UserId: userID,
		Id:     id,
	})

	return
}

func (s Controller) ChangeMessageParent(ctx context.Context, id, userID, parentID int64, updatedAt string) error {
	_, err := s.client.ChangeMessageParent(ctx, &search.ChangeMessageParentRequest{
		Id:        id,
		UserId:    userID,
		ParentId:  parentID,
		UpdatedAt: updatedAt,
	})

	return err
}

func (s Controller) UpdateMessage(ctx context.Context, id, userID int64, name, title, text *string, updatedAt string) (err error) {
	slog.Debug("update search message", slog.Int64("id", id), slog.Int64("user_id", userID), slog.Any("name", name), slog.Any("title", title), slog.Any("text", text))

	_, err = s.client.UpdateMessage(ctx, &search.UpdateMessageRequest{
		Id:        id,
		Text:      text,
		Title:     title,
		Name:      name,
		UserId:    userID,
		UpdatedAt: updatedAt,
	})

	return
}

func (s Controller) PublishMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) (err error) {
	slog.Debug("publish search messages", slog.Any("ids", ids), slog.Int64("user_id", userID), slog.String("updated_at", updatedAt))

	_, err = s.client.PublishMessages(ctx, &search.PublishMessagesRequest{
		Ids:       ids,
		UserId:    userID,
		UpdatedAt: updatedAt,
	})

	return
}

func (s Controller) PrivateMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) (err error) {
	slog.Debug("private search messages", slog.Any("ids", ids), slog.Int64("user_id", userID), slog.String("updated_at", updatedAt))

	_, err = s.client.PrivateMessages(ctx, &search.PrivateMessagesRequest{
		Ids:       ids,
		UserId:    userID,
		UpdatedAt: updatedAt,
	})

	return
}

func (s Controller) SaveFile(ctx context.Context, id, userID int64, name, description, mime string, private bool, size int64, createdAt, updatedAt string) (err error) {
	slog.Debug("save file",
		slog.Int64("id", id),
		slog.Int64("user_id", userID),
		slog.String("name", name),
		slog.String("description", description),
		slog.String("mime", mime),
		slog.Bool("private", private),
		slog.Int64("size", size),
	)

	_, err = s.client.SaveFile(ctx, &search.SaveFileRequest{
		Id:          id,
		UserId:      userID,
		Name:        name,
		Description: description,
		Mime:        mime,
		Private:     private,
		Size:        size,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	})

	return
}

func (s Controller) PublishFiles(ctx context.Context, ids []int64, userID int64, updatedAt string) (err error) {
	slog.Debug("publish files", slog.Any("ids", ids), slog.Int64("user_id", userID))

	_, err = s.client.PublishFiles(ctx, &search.PublishFilesRequest{
		Ids:       ids,
		UserId:    userID,
		UpdatedAt: updatedAt,
	})

	return
}

func (s Controller) PrivateFiles(ctx context.Context, ids []int64, userID int64, updatedAt string) (err error) {
	slog.Debug("private files", slog.Any("ids", ids), slog.Int64("user_id", userID))

	_, err = s.client.PrivateFiles(ctx, &search.PrivateFilesRequest{
		Ids:       ids,
		UserId:    userID,
		UpdatedAt: updatedAt,
	})

	return
}

func (s Controller) DeleteFiles(ctx context.Context, ids []int64, userID int64) (err error) {
	slog.Debug("delete files", slog.Any("ids", ids), slog.Int64("user_id", userID))

	_, err = s.client.DeleteFiles(ctx, &search.DeleteFilesRequest{
		Ids:    ids,
		UserId: userID,
	})

	return
}

func (s Controller) SaveTranslation(ctx context.Context, userID, messageID int64, lang string, title, text string, createdAt, updatedAt string) (err error) {
	slog.Debug("save translation", slog.Int64("user_id", userID), slog.Int64("message_id", messageID), slog.String("lang", lang), slog.String("title", title), slog.String("text", text))

	_, err = s.client.SaveTranslation(ctx, &search.SaveTranslationRequest{
		UserId:    userID,
		MessageId: messageID,
		Lang:      lang,
		Text:      text,
		Title:     title,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	})

	return
}

func (s Controller) DeleteTranslation(ctx context.Context, messageID int64, lang string) (err error) {
	slog.Debug("delete translation", slog.Int64("message_id", messageID), slog.String("lang", lang))

	_, err = s.client.DeleteTranslation(ctx, &search.DeleteTranslationRequest{
		MessageId: messageID,
		Lang:      lang,
	})

	return
}

func (s Controller) UpdateTranslation(ctx context.Context, messageID int64, lang string, title, text *string, updatedAt string) (err error) {
	slog.Debug("update translation", slog.Int64("message_id", messageID), slog.String("lang", lang), slog.Any("title", title), slog.Any("text", text))

	_, err = s.client.UpdateTranslation(ctx, &search.UpdateTranslationRequest{
		MessageId: messageID,
		Lang:      lang,
		Title:     title,
		Text:      text,
		UpdatedAt: updatedAt,
	})

	return
}

func (s Controller) SearchMessages(ctx context.Context, userID int64, substr string, parentID int64, name string, public int32) (list []*model.Message, err error) {
	slog.Debug("search messages",
		slog.Int64("user_id", userID),
		slog.String("substr", substr),
		slog.Int64("parent_id", parentID),
		slog.Int("public", int(public)),
		slog.String("name", name),
	)

	res, err := s.client.SearchMessages(ctx, &search.SearchMessagesRequest{
		Substr:   substr,
		UserId:   userID,
		ParentId: &parentID,
		Public:   &public,
		Name:     &name,
	})
	if err != nil {
		return nil, err
	}

	list = model.MapMessagesFromProto(model.MessageFromProto, res.List)

	slog.Debug("found messages", slog.Int("count", len(list)))

	return
}
