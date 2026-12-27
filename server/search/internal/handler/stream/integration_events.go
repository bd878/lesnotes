package stream

import (
	"context"
	"google.golang.org/protobuf/proto"

	"log/slog"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/api/translations"
	filesevents "github.com/bd878/gallery/server/files/pkg/events"
	"github.com/bd878/gallery/server/internal/am"
	messageevents "github.com/bd878/gallery/server/messages/pkg"
)

type MessagesController interface {
	SaveMessage(ctx context.Context, id, userID, parentID int64, name, title, text string, private, childrenPrivate bool, createdAt, updatedAt string) error
	ChangeMessageParent(ctx context.Context, id, userID, parentID int64, updatedAt string) error
	UpdateMessage(ctx context.Context, id, userID int64, name, title, text *string, updatedAt string) error
	PublishMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) error
	PrivateMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) error
	DeleteMessage(ctx context.Context, id, userID int64) error
}

type FilesController interface {
	SaveFile(ctx context.Context, id, userID int64, name, description, mime string, private bool, size int64, createdAt, updatedAt string) error
	PublishFiles(ctx context.Context, ids []int64, userID int64, updatedAt string) error
	PrivateFiles(ctx context.Context, ids []int64, userID int64, updatedAt string) error
	DeleteFiles(ctx context.Context, ids []int64, userID int64) error
}

type TranslationsController interface {
	SaveTranslation(ctx context.Context, userID, messageID int64, lang, title, text string, createdAt, updatedAt string) error
	DeleteTranslation(ctx context.Context, messageID int64, lang string) error
	UpdateTranslation(ctx context.Context, messageID int64, lang string, title, text *string, updatedAt string) error
}

type integrationHandlers struct {
	messages     MessagesController
	files        FilesController
	translations TranslationsController
}

var _ am.MessageHandler[am.EventMessage] = (*integrationHandlers)(nil)

func NewIntegrationEventHandlers(messages MessagesController,
	files FilesController, translations TranslationsController) am.MessageHandler[am.EventMessage] {
	return integrationHandlers{
		messages:     messages,
		translations: translations,
		files:        files,
	}
}

func (h integrationHandlers) HandleMessage(ctx context.Context, msg am.EventMessage) error {
	slog.Debug("handle message", slog.String("name", msg.MessageName()))

	switch msg.MessageName() {
	case messageevents.MessageCreatedEvent:
		return h.handleMessageCreated(ctx, msg)
	case messageevents.MessageRestoredEvent:
		return h.handleMessageRestored(ctx, msg)
	case messageevents.MessageDeletedEvent:
		return h.handleMessageDeleted(ctx, msg)
	case messageevents.MessageParentChangedEvent:
		return h.handleMessageParentChanged(ctx, msg)
	case messageevents.MessageUpdatedEvent:
		return h.handleMessageUpdated(ctx, msg)
	case messageevents.MessagesPublishEvent:
		return h.handleMessagesPublish(ctx, msg)
	case messageevents.MessagesPrivateEvent:
		return h.handleMessagesPrivate(ctx, msg)

	case filesevents.FileUploadedEvent:
		return h.handleFileUploaded(ctx, msg)
	case filesevents.FilesDeletedEvent:
		return h.handleFilesDeleted(ctx, msg)
	case filesevents.FilesPublishedEvent:
		return h.handleFilesPublished(ctx, msg)
	case filesevents.FilesPrivatedEvent:
		return h.handleFilesPrivated(ctx, msg)

	case messageevents.TranslationCreatedEvent:
		return h.handleTranslationCreated(ctx, msg)
	case messageevents.TranslationDeletedEvent:
		return h.handleTranslationDeleted(ctx, msg)
	case messageevents.TranslationUpdatedEvent:
		return h.handleTranslationUpdated(ctx, msg)
	}

	return nil
}

func (h integrationHandlers) handleMessageCreated(ctx context.Context, msg am.EventMessage) error {
	m := &messages.MessageCreated{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.messages.SaveMessage(ctx, m.GetId(), m.GetUserId(), m.GetParentId(), m.GetName(),
		m.GetTitle(), m.GetText(), m.GetPrivate(), m.GetChildrenPrivate(), m.GetCreatedAt(), m.GetUpdatedAt())
}

func (h integrationHandlers) handleMessageRestored(ctx context.Context, msg am.EventMessage) error {
	m := &messages.MessageRestored{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.messages.SaveMessage(ctx, m.Id, m.UserId, m.ParentId, m.Name,
		m.Title, m.Text, m.Private, m.ChildrenPrivate, m.CreatedAt, m.UpdatedAt)
}

func (h integrationHandlers) handleMessageDeleted(ctx context.Context, msg am.EventMessage) error {
	m := &messages.MessageDeleted{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.messages.DeleteMessage(ctx, m.GetId(), m.GetUserId())
}

func (h integrationHandlers) handleMessageParentChanged(ctx context.Context, msg am.EventMessage) error {
	m := &messages.MessageParentChanged{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.messages.ChangeMessageParent(ctx, m.GetId(), m.GetUserId(), m.GetParentId(), m.GetUpdatedAt())
}

func (h integrationHandlers) handleMessageUpdated(ctx context.Context, msg am.EventMessage) error {
	m := &messages.MessageUpdated{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.messages.UpdateMessage(ctx, m.GetId(), m.GetUserId(), m.Name, m.Title, m.Text, m.GetUpdatedAt())
}

func (h integrationHandlers) handleMessagesPublish(ctx context.Context, msg am.EventMessage) error {
	m := &messages.MessagesPublished{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.messages.PublishMessages(ctx, m.GetIds(), m.GetUserId(), m.GetUpdatedAt())
}

func (h integrationHandlers) handleMessagesPrivate(ctx context.Context, msg am.EventMessage) error {
	m := &messages.MessagesPrivated{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.messages.PrivateMessages(ctx, m.GetIds(), m.GetUserId(), m.GetUpdatedAt())
}

func (h integrationHandlers) handleFileUploaded(ctx context.Context, msg am.EventMessage) error {
	m := &files.FileUploaded{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.files.SaveFile(ctx, m.GetId(), m.GetUserId(), m.GetName(),
		m.GetDescription(), m.GetMime(), m.GetPrivate(), m.GetSize(), m.GetCreatedAt(), m.GetUpdatedAt())
}

func (h integrationHandlers) handleFilesDeleted(ctx context.Context, msg am.EventMessage) error {
	m := &files.FilesDeleted{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.files.DeleteFiles(ctx, m.GetIds(), m.GetUserId())
}

func (h integrationHandlers) handleFilesPublished(ctx context.Context, msg am.EventMessage) error {
	m := &files.FilesPublished{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.files.PublishFiles(ctx, m.GetIds(), m.GetUserId(), m.GetUpdatedAt())
}

func (h integrationHandlers) handleFilesPrivated(ctx context.Context, msg am.EventMessage) error {
	m := &files.FilesPrivated{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.files.PrivateFiles(ctx, m.GetIds(), m.GetUserId(), m.GetUpdatedAt())
}

func (h integrationHandlers) handleTranslationCreated(ctx context.Context, msg am.EventMessage) error {
	m := &translations.TranslationCreated{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.translations.SaveTranslation(ctx, m.GetUserId(), m.GetId(),
		m.GetLang(), m.GetTitle(), m.GetText(), m.GetCreatedAt(), m.GetUpdatedAt())
}

func (h integrationHandlers) handleTranslationDeleted(ctx context.Context, msg am.EventMessage) error {
	m := &translations.TranslationDeleted{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.translations.DeleteTranslation(ctx, m.GetId(), m.GetLang())
}

func (h integrationHandlers) handleTranslationUpdated(ctx context.Context, msg am.EventMessage) error {
	m := &translations.TranslationUpdated{}
	if err := proto.Unmarshal(msg.Data(), m); err != nil {
		return err
	}

	return h.translations.UpdateTranslation(ctx, m.GetId(), m.GetLang(), m.Title, m.Text, m.GetUpdatedAt())
}
