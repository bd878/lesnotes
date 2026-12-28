package machine

import (
	"context"
	"log/slog"

	"github.com/bd878/gallery/server/api/search"
	"github.com/bd878/gallery/server/db/search/pkg/machine"
	"github.com/hashicorp/raft"
	"google.golang.org/protobuf/proto"
)

type MessagesRepository interface {
	SaveMessage(ctx context.Context, id, userID, parentID int64, name, title, text string, private, childrenPrivate bool, createdAt, updatedAt string) error
	ChangeMessageParent(ctx context.Context, id, userID, parentID int64, updatedAt string) error
	UpdateMessage(ctx context.Context, id, userID int64, name, title, text *string, updatedAt string) error
	PrivateMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) error
	PublishMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) error
	DeleteMessage(ctx context.Context, id, userID int64) error
}

type FilesRepository interface {
	SaveFile(ctx context.Context, id, userID int64, name, description, mime string, private bool, size int64, createdAt, updatedAt string) (err error)
	DeleteFiles(ctx context.Context, id []int64, userID int64) (err error)
	PublishFiles(ctx context.Context, id []int64, userID int64, updatedAt string) (err error)
	PrivateFiles(ctx context.Context, id []int64, userID int64, updatedAt string) (err error)
}

type TranslationsRepository interface {
	SaveTranslation(ctx context.Context, userID, messageID int64, lang, title, text string, createdAt, updatedAt string) error
	DeleteTranslation(ctx context.Context, messageID int64, lang string) error
	UpdateTranslation(ctx context.Context, messageID int64, lang string, title, text *string, updatedAt string) error
}

type Dumper interface {
	Open(ctx context.Context) error
	Read() (*search.SearchSnapshot, error)
	Close() error

	WithRestoreTx(ctx context.Context, restore func(context.Context) error) error
	Restore(ctx context.Context, snapshot *search.SearchSnapshot) error
}

var _ raft.FSM = (*Machine)(nil)

type Machine struct {
	dumper           Dumper
	messagesRepo     MessagesRepository
	filesRepo        FilesRepository
	translationsRepo TranslationsRepository
}

func New(messagesRepo MessagesRepository, filesRepo FilesRepository,
	translationsRepo TranslationsRepository, dumper Dumper) *Machine {
	return &Machine{
		dumper:           dumper,
		messagesRepo:     messagesRepo,
		filesRepo:        filesRepo,
		translationsRepo: translationsRepo,
	}
}

func (f *Machine) Apply(record *raft.Log) interface{} {
	buf := record.Data
	reqType := machine.RequestType(buf[0])
	switch reqType {
	case machine.AppendMessageRequest:
		return f.applyAppendMessage(buf[1:])
	case machine.ChangeMessageParentRequest:
		return f.applyChangeMessageParent(buf[1:])
	case machine.UpdateMessageRequest:
		return f.applyUpdateMessage(buf[1:])
	case machine.DeleteMessageRequest:
		return f.applyDeleteMessage(buf[1:])
	case machine.PublishMessagesRequest:
		return f.applyPublishMessages(buf[1:])
	case machine.PrivateMessagesRequest:
		return f.applyPrivateMessages(buf[1:])
	case machine.AppendFileRequest:
		return f.applyAppendFile(buf[1:])
	case machine.DeleteFilesRequest:
		return f.applyDeleteFiles(buf[1:])
	case machine.PublishFilesRequest:
		return f.applyPublishFiles(buf[1:])
	case machine.PrivateFilesRequest:
		return f.applyPrivateFiles(buf[1:])
	case machine.AppendTranslationRequest:
		return f.applyAppendTranslation(buf[1:])
	case machine.DeleteTranslationRequest:
		return f.applyDeleteTranslation(buf[1:])
	case machine.UpdateTranslationRequest:
		return f.applyUpdateTranslation(buf[1:])
	default:
		slog.Error("unknown request type", slog.Int("type", int(reqType)))
	}
	return nil
}

func (f *Machine) applyAppendMessage(raw []byte) interface{} {
	var cmd search.AppendMessageCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.messagesRepo.SaveMessage(context.TODO(), cmd.Id, cmd.UserId, cmd.ParentId, cmd.Name, cmd.Title, cmd.Text, cmd.Private, cmd.ChildrenPrivate, cmd.CreatedAt, cmd.UpdatedAt)
}

func (f *Machine) applyChangeMessageParent(raw []byte) interface{} {
	var cmd search.ChangeMessageParentCommand
	if err := proto.Unmarshal(raw, &cmd); err != nil {
		return err
	}

	return f.messagesRepo.ChangeMessageParent(context.Background(), cmd.Id, cmd.UserId, cmd.ParentId, cmd.UpdatedAt)
}

func (f *Machine) applyUpdateMessage(raw []byte) interface{} {
	var cmd search.UpdateMessageCommand
	proto.Unmarshal(raw, &cmd)

	return f.messagesRepo.UpdateMessage(context.TODO(), cmd.Id, cmd.UserId, cmd.Name, cmd.Title, cmd.Text, cmd.UpdatedAt)
}

func (f *Machine) applyDeleteMessage(raw []byte) interface{} {
	var cmd search.DeleteMessageCommand
	proto.Unmarshal(raw, &cmd)

	return f.messagesRepo.DeleteMessage(context.TODO(), cmd.Id, cmd.UserId)
}

func (f *Machine) applyPublishMessages(raw []byte) interface{} {
	var cmd search.PublishMessagesCommand
	proto.Unmarshal(raw, &cmd)

	return f.messagesRepo.PublishMessages(context.TODO(), cmd.Ids, cmd.UserId, cmd.UpdatedAt)
}

func (f *Machine) applyPrivateMessages(raw []byte) interface{} {
	var cmd search.PrivateMessagesCommand
	proto.Unmarshal(raw, &cmd)

	return f.messagesRepo.PrivateMessages(context.TODO(), cmd.Ids, cmd.UserId, cmd.UpdatedAt)
}

func (f *Machine) applyAppendFile(raw []byte) interface{} {
	var cmd search.AppendFileCommand
	proto.Unmarshal(raw, &cmd)

	return f.filesRepo.SaveFile(context.TODO(), cmd.Id, cmd.UserId, cmd.Name, cmd.Description, cmd.Mime, cmd.Private, cmd.Size, cmd.CreatedAt, cmd.UpdatedAt)
}

func (f *Machine) applyDeleteFiles(raw []byte) interface{} {
	var cmd search.DeleteFilesCommand
	proto.Unmarshal(raw, &cmd)

	return f.filesRepo.DeleteFiles(context.TODO(), cmd.Ids, cmd.UserId)
}

func (f *Machine) applyPublishFiles(raw []byte) interface{} {
	var cmd search.PublishFilesCommand
	proto.Unmarshal(raw, &cmd)

	return f.filesRepo.PublishFiles(context.TODO(), cmd.Ids, cmd.UserId, cmd.UpdatedAt)
}

func (f *Machine) applyPrivateFiles(raw []byte) interface{} {
	var cmd search.PrivateFilesCommand
	proto.Unmarshal(raw, &cmd)

	return f.filesRepo.PrivateFiles(context.TODO(), cmd.Ids, cmd.UserId, cmd.UpdatedAt)
}

func (f *Machine) applyAppendTranslation(raw []byte) interface{} {
	var cmd search.AppendTranslationCommand
	proto.Unmarshal(raw, &cmd)

	return f.translationsRepo.SaveTranslation(context.TODO(), cmd.UserId, cmd.MessageId, cmd.Lang, cmd.Title, cmd.Text, cmd.CreatedAt, cmd.UpdatedAt)
}

func (f *Machine) applyDeleteTranslation(raw []byte) interface{} {
	var cmd search.DeleteTranslationCommand
	proto.Unmarshal(raw, &cmd)

	return f.translationsRepo.DeleteTranslation(context.TODO(), cmd.MessageId, cmd.Lang)
}

func (f *Machine) applyUpdateTranslation(raw []byte) interface{} {
	var cmd search.UpdateTranslationCommand
	proto.Unmarshal(raw, &cmd)

	return f.translationsRepo.UpdateTranslation(context.TODO(), cmd.MessageId, cmd.Lang, cmd.Title, cmd.Text, cmd.UpdatedAt)
}
