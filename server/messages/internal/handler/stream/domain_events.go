package stream

import (
	"context"
	"google.golang.org/protobuf/proto"
	"log/slog"

	"github.com/bd878/gallery/server/api/comments"
	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/api/translations"
	"github.com/bd878/gallery/server/internal/am"

	"github.com/bd878/gallery/server/internal/ddd"
	"github.com/bd878/gallery/server/messages/internal/domain"
	"github.com/bd878/gallery/server/messages/pkg"
)

type domainHandler[T ddd.Event] struct {
	stream am.EventStream
}

var _ ddd.EventHandler[ddd.Event] = (*domainHandler[ddd.Event])(nil)

func NewDomainEventHandlers(stream am.EventStream) *domainHandler[ddd.Event] {
	return &domainHandler[ddd.Event]{stream}
}

func RegisterDomainEventHandlers(subscriber ddd.EventSubscriber[ddd.Event], handlers ddd.EventHandler[ddd.Event]) {
	subscriber.Subscribe(handlers,
		domain.MessageCreatedEvent,
		domain.MessageDeletedEvent,
		domain.MessageRestoredEvent,
		domain.MessagesPrivateEvent,
		domain.MessagesPublishEvent,
		domain.MessageUpdatedEvent,
		domain.MessageParentChangedEvent,

		domain.TranslationCreatedEvent,
		domain.TranslationDeletedEvent,
		domain.TranslationUpdatedEvent,

		domain.CommentCreatedEvent,
		domain.CommentDeletedEvent,
		domain.CommentUpdatedEvent,
		domain.MessageCommentsDeletedEvent,
	)
}

func (h domainHandler[T]) HandleEvent(ctx context.Context, event T) (err error) {
	slog.Debug("handle event",
		slog.String("name", event.EventName()),
		slog.Any("id", event.ID()),
		slog.Any("payload", event.Payload()),
	)

	switch event.EventName() {
	case domain.MessageCreatedEvent:
		return h.onMessageCreated(ctx, event)
	case domain.MessageDeletedEvent:
		return h.onMessageDeleted(ctx, event)
	case domain.MessageRestoredEvent:
		return h.onMessageRestored(ctx, event)
	case domain.MessageParentChangedEvent:
		return h.onMessageParentChanged(ctx, event)
	case domain.MessageUpdatedEvent:
		return h.onMessageUpdated(ctx, event)
	case domain.MessagesPrivateEvent:
		return h.onMessagesPrivate(ctx, event)
	case domain.MessagesPublishEvent:
		return h.onMessagesPublish(ctx, event)

	case domain.TranslationCreatedEvent:
		return h.onTranslationCreated(ctx, event)
	case domain.TranslationUpdatedEvent:
		return h.onTranslationUpdated(ctx, event)
	case domain.TranslationDeletedEvent:
		return h.onTranslationDeleted(ctx, event)

	case domain.CommentCreatedEvent:
		return h.onCommentCreated(ctx, event)
	case domain.CommentUpdatedEvent:
		return h.onCommentUpdated(ctx, event)
	case domain.CommentDeletedEvent:
		return h.onCommentDeleted(ctx, event)
	case domain.MessageCommentsDeletedEvent:
		return h.onMessageCommentsDeleted(ctx, event)
	}
	return nil
}

func (h domainHandler[T]) onMessageCreated(ctx context.Context, event ddd.Event) error {
	// TODO: add serde, create message in am EventPublisher : am/event_messages.go
	payload := event.Payload().(*domain.MessageCreated)
	data, err := proto.Marshal(&messages.MessageCreated{
		Id:              payload.ID,
		ParentId:        payload.ParentID,
		ChildrenPrivate: &payload.ChildrenPrivate,
		UserId:          payload.UserID,
		FileIds:         payload.FileIDs,
		Text:            payload.Text,
		Title:           payload.Title,
		Name:            payload.Name,
		Private:         payload.Private,
		CreatedAt:       payload.CreatedAt,
		UpdatedAt:       payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.MessagesChannel, am.NewEventMessage(event.ID(), pkg.MessageCreatedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onMessageDeleted(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.MessageDeleted)
	data, err := proto.Marshal(&messages.MessageDeleted{
		Id:     payload.ID,
		UserId: payload.UserID,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.MessagesChannel, am.NewEventMessage(event.ID(), pkg.MessageDeletedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onMessageRestored(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.MessageRestored)
	data, err := proto.Marshal(&messages.MessageRestored{
		Id:              payload.ID,
		UserId:          payload.UserID,
		ParentId:        payload.ParentID,
		ChildrenPrivate: payload.ChildrenPrivate,
		Name:            payload.Name,
		Title:           payload.Title,
		Text:            payload.Text,
		Private:         payload.Private,
		CreatedAt:       payload.CreatedAt,
		UpdatedAt:       payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.MessagesChannel, am.NewEventMessage(event.ID(), pkg.MessageRestoredEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onMessageParentChanged(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.MessageParentChanged)
	data, err := proto.Marshal(&messages.MessageParentChanged{
		Id:        payload.ID,
		UserId:    payload.UserID,
		ParentId:  payload.ParentID,
		UpdatedAt: payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.MessagesChannel, am.NewEventMessage(event.ID(), pkg.MessageParentChangedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onMessageUpdated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.MessageUpdated)
	data, err := proto.Marshal(&messages.MessageUpdated{
		Id:        payload.ID,
		UserId:    payload.UserID,
		FileIds:   payload.FileIDs,
		Text:      payload.Text,
		Title:     payload.Title,
		Name:      payload.Name,
		UpdatedAt: payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.MessagesChannel, am.NewEventMessage(event.ID(), pkg.MessageUpdatedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onMessagesPrivate(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.MessagesPrivated)
	data, err := proto.Marshal(&messages.MessagesPrivated{
		Ids:       payload.IDs,
		UserId:    payload.UserID,
		UpdatedAt: payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.MessagesChannel, am.NewEventMessage(event.ID(), pkg.MessagesPrivateEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onMessagesPublish(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.MessagesPublished)
	data, err := proto.Marshal(&messages.MessagesPublished{
		Ids:       payload.IDs,
		UserId:    payload.UserID,
		UpdatedAt: payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.MessagesChannel, am.NewEventMessage(event.ID(), pkg.MessagesPublishEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onTranslationCreated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.TranslationCreated)
	data, err := proto.Marshal(&translations.TranslationCreated{
		Id:        payload.MessageID,
		UserId:    payload.UserID,
		Lang:      payload.Lang,
		Text:      payload.Text,
		Title:     payload.Title,
		CreatedAt: payload.CreatedAt,
		UpdatedAt: payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.TranslationsChannel, am.NewEventMessage(event.ID(), pkg.TranslationCreatedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onTranslationDeleted(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.TranslationDeleted)
	data, err := proto.Marshal(&translations.TranslationDeleted{
		Id:   payload.MessageID,
		Lang: payload.Lang,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.TranslationsChannel, am.NewEventMessage(event.ID(), pkg.TranslationDeletedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onTranslationUpdated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.TranslationUpdated)
	data, err := proto.Marshal(&translations.TranslationUpdated{
		Id:        payload.MessageID,
		Lang:      payload.Lang,
		Text:      payload.Text,
		Title:     payload.Title,
		UpdatedAt: payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.TranslationsChannel, am.NewEventMessage(event.ID(), pkg.TranslationUpdatedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onCommentCreated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.CommentCreated)
	data, err := proto.Marshal(&comments.CommentCreated{
		MessageId: payload.MessageID,
		Id:        payload.ID,
		UserId:    payload.UserID,
		Text:      payload.Text,
		CreatedAt: payload.CreatedAt,
		UpdatedAt: payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.CommentsChannel, am.NewEventMessage(event.ID(), pkg.CommentCreatedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onCommentUpdated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.CommentUpdated)
	data, err := proto.Marshal(&comments.CommentUpdated{
		Id:        payload.ID,
		UserId:    payload.UserID,
		Text:      payload.Text,
		UpdatedAt: payload.UpdatedAt,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.CommentsChannel, am.NewEventMessage(event.ID(), pkg.CommentUpdatedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onCommentDeleted(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.CommentDeleted)
	data, err := proto.Marshal(&comments.CommentDeleted{
		Id:     payload.ID,
		UserId: payload.UserID,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.CommentsChannel, am.NewEventMessage(event.ID(), pkg.CommentDeletedEvent, data, event.Metadata()))
}

func (h domainHandler[T]) onMessageCommentsDeleted(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.MessageCommentsDeleted)
	data, err := proto.Marshal(&comments.MessageCommentsDeleted{
		MessageId: payload.MessageID,
	})
	if err != nil {
		return err
	}

	return h.stream.Publish(ctx, pkg.CommentsChannel, am.NewEventMessage(event.ID(), pkg.MessageCommentsDeletedEvent, data, event.Metadata()))
}
