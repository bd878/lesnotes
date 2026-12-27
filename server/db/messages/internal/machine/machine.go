package machine

import (
	"context"
	"log/slog"

	"github.com/hashicorp/raft"
	"google.golang.org/protobuf/proto"

	"github.com/bd878/gallery/server/api/comments"
	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/api/translations"
	"github.com/bd878/gallery/server/db/messages/pkg/machine"
)

type MessagesRepository interface {
	CreateMessage(ctx context.Context, userID, id, parentID int64, text, title, name string, private, childrenPrivate bool, createdAt, updatedAt string) error
	ReorderMessage(ctx context.Context, userID, id, parentID, beforeID, afterID int64, updatedAt string) error
	Update(ctx context.Context, userID, id int64, text, title, name *string, updatedAt string) (err error)
	DeleteMessage(ctx context.Context, userID, id int64) error
	RestoreMessage(ctx context.Context, userID, id int64) error
	Publish(ctx context.Context, userID int64, ids []int64, updatedAt string) (err error)
	Private(ctx context.Context, userID int64, ids []int64, updatedAt string) (err error)
	DeleteUserMessages(ctx context.Context, userID int64) (err error)
}

type TranslationsRepository interface {
	SaveTranslation(ctx context.Context, messageID int64, lang, text, title, createdAt, updatedAt string) (err error)
	UpdateTranslation(ctx context.Context, messageID int64, lang string, text, title *string, updatedAt string) (err error)
	DeleteTranslation(ctx context.Context, messageID int64, lang string) (err error)
	DeleteMessageTranslations(ctx context.Context, messageID int64) (err error)
	RestoreMessageTranslations(ctx context.Context, messageID int64) (err error)
}

type CommentsRepository interface {
	Create(ctx context.Context, id, userID, messageID int64, text string, metadata []byte, createdAt, updatedAt string) (err error)
	Update(ctx context.Context, id, userID int64, text *string, updatedAt string) (err error)
	Delete(ctx context.Context, id, userID int64) (err error)
	DeleteMessageComments(ctx context.Context, messageID int64) (err error)
}

type Dumper interface {
	Open(ctx context.Context)
	Read() (*messages.MessagesSnapshot, error)
	Close() error

	WithRestoreTx(ctx context.Context, restore func(context.Context) error) error
	Restore(ctx context.Context, snapshot *messages.MessagesSnapshot) error
}

var _ raft.FSM = (*Machine)(nil)

type Machine struct {
	dumper           Dumper
	messagesRepo     MessagesRepository
	commentsRepo     CommentsRepository
	translationsRepo TranslationsRepository
}

func New(messagesRepo MessagesRepository, translationsRepo TranslationsRepository,
	commentsRepo CommentsRepository, dumper Dumper) *Machine {
	return &Machine{
		dumper:           dumper,
		commentsRepo:     commentsRepo,
		messagesRepo:     messagesRepo,
		translationsRepo: translationsRepo,
	}
}

func (f *Machine) Apply(record *raft.Log) interface{} {
	buf := record.Data
	reqType := machine.RequestType(buf[0])
	switch reqType {
	case machine.AppendRequest:
		return f.applyAppend(buf[1:])
	case machine.UpdateRequest:
		return f.applyUpdate(buf[1:])
	case machine.ReorderRequest:
		return f.applyReorder(buf[1:])
	case machine.DeleteUserMessagesRequest:
		return f.applyDeleteUserMessages(buf[1:])
	case machine.RestoreMessageRequest:
		return f.applyRestoreMessage(buf[1:])
	case machine.DeleteRequest:
		return f.applyDelete(buf[1:])
	case machine.PublishRequest:
		return f.applyPublish(buf[1:])
	case machine.PrivateRequest:
		return f.applyPrivate(buf[1:])
	case machine.AppendTranslationRequest:
		return f.applyAppendTranslation(buf[1:])
	case machine.UpdateTranslationRequest:
		return f.applyUpdateTranslation(buf[1:])
	case machine.DeleteTranslationRequest:
		return f.applyDeleteTranslation(buf[1:])
	case machine.AppendCommentRequest:
		return f.applyAppendComment(buf[1:])
	case machine.UpdateCommentRequest:
		return f.applyUpdateComment(buf[1:])
	case machine.DeleteCommentRequest:
		return f.applyDeleteComment(buf[1:])
	case machine.DeleteMessageCommentsRequest:
		return f.applyDeleteMessageComments(buf[1:])
	default:
		slog.Error("unknown request type", slog.Any("type", reqType))
	}
	return nil
}

func (f *Machine) applyAppend(raw []byte) interface{} {
	var cmd messages.AppendCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.messagesRepo.CreateMessage(context.TODO(), cmd.UserId, cmd.Id, cmd.ParentId,
		cmd.Text, cmd.Title, cmd.Name, cmd.Private, cmd.ChildrenPrivate, cmd.CreatedAt, cmd.UpdatedAt)
}

func (f *Machine) applyUpdate(raw []byte) interface{} {
	var cmd messages.UpdateCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.messagesRepo.Update(context.TODO(), cmd.UserId, cmd.Id, cmd.Text, cmd.Title, cmd.Name, cmd.UpdatedAt)
}

func (f *Machine) applyReorder(raw []byte) error {
	var cmd messages.ReorderCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.messagesRepo.ReorderMessage(context.Background(), cmd.UserId, cmd.Id, cmd.ParentId,
		cmd.BeforeId, cmd.AfterId, cmd.UpdatedAt)
}

func (f *Machine) applyDeleteUserMessages(raw []byte) interface{} {
	var cmd messages.DeleteUserMessagesCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.messagesRepo.DeleteUserMessages(context.TODO(), cmd.UserId)
}

// TODO: Make delete and restore atomic across repositories.
// Translation updates or comment deletion can fail after the message change commits.
func (f *Machine) applyDelete(raw []byte) interface{} {
	var cmd messages.DeleteCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	ctx := context.Background()
	if err := f.messagesRepo.DeleteMessage(ctx, cmd.UserId, cmd.Id); err != nil {
		return err
	}

	if err := f.translationsRepo.DeleteMessageTranslations(ctx, cmd.Id); err != nil {
		return err
	}

	return f.commentsRepo.DeleteMessageComments(ctx, cmd.Id)
}

func (f *Machine) applyRestoreMessage(raw []byte) interface{} {
	var cmd messages.RestoreCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	ctx := context.Background()
	if err := f.messagesRepo.RestoreMessage(ctx, cmd.UserId, cmd.Id); err != nil {
		return err
	}

	return f.translationsRepo.RestoreMessageTranslations(ctx, cmd.Id)
}

func (f *Machine) applyPublish(raw []byte) interface{} {
	var cmd messages.PublishCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.messagesRepo.Publish(context.TODO(), cmd.UserId, cmd.Ids, cmd.UpdatedAt)
}

func (f *Machine) applyPrivate(raw []byte) interface{} {
	var cmd messages.PrivateCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.messagesRepo.Private(context.TODO(), cmd.UserId, cmd.Ids, cmd.UpdatedAt)
}

func (f *Machine) applyAppendTranslation(raw []byte) interface{} {
	var cmd translations.AppendTranslationCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.translationsRepo.SaveTranslation(context.TODO(), cmd.MessageId, cmd.Lang, cmd.Title, cmd.Text, cmd.CreatedAt, cmd.UpdatedAt)
}

func (f *Machine) applyUpdateTranslation(raw []byte) interface{} {
	var cmd translations.UpdateTranslationCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.translationsRepo.UpdateTranslation(context.TODO(), cmd.MessageId, cmd.Lang, cmd.Title, cmd.Text, cmd.UpdatedAt)
}

func (f *Machine) applyDeleteTranslation(raw []byte) interface{} {
	var cmd translations.DeleteTranslationCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.translationsRepo.DeleteTranslation(context.TODO(), cmd.MessageId, cmd.Lang)
}

func (f *Machine) applyAppendComment(raw []byte) interface{} {
	var cmd comments.AppendCommentCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.commentsRepo.Create(context.TODO(), cmd.Id, cmd.UserId, cmd.MessageId, cmd.Text, cmd.Metadata, cmd.CreatedAt, cmd.UpdatedAt)
}

func (f *Machine) applyUpdateComment(raw []byte) interface{} {
	var cmd comments.UpdateCommentCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.commentsRepo.Update(context.TODO(), cmd.Id, cmd.UserId, cmd.Text, cmd.UpdatedAt)
}

func (f *Machine) applyDeleteComment(raw []byte) interface{} {
	var cmd comments.DeleteCommentCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.commentsRepo.Delete(context.TODO(), cmd.Id, cmd.UserId)
}

func (f *Machine) applyDeleteMessageComments(raw []byte) interface{} {
	var cmd comments.DeleteMessageCommentsCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.commentsRepo.DeleteMessageComments(context.TODO(), cmd.MessageId)
}
