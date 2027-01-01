package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/files/internal/domain"
	"github.com/bd878/gallery/server/internal/ddd"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

type FilesRepository interface {
	SaveFile(ctx context.Context, reader io.Reader, userID, id int64, private bool, name, description, mime, createdAt, updatedAt string) (size int64, err error)
	GetMetaByID(ctx context.Context, id, viewerID int64) (file *files.File, err error)
	GetMetaByName(ctx context.Context, fileName string, viewerID int64) (file *files.File, err error)
	DeleteFiles(ctx context.Context, userID int64, ids []int64) (err error)
	ReadFile(ctx context.Context, oid int32, writer io.Writer) (err error)
	ListFiles(ctx context.Context, userID int64, limit, offset int32, ascending, private bool) (list []*files.File, isLastPage bool, err error)
	SetPrivate(ctx context.Context, userID int64, ids []int64, private bool, updatedAt string) error
}

type MessagesRepository interface {
	SyncMessageFiles(ctx context.Context, messageID, userID int64, fileIDs []int64, private *bool) ([]int64, error)
	ReadMessageFileIDs(ctx context.Context, messageID, ownerID int64) ([]int64, error)
	ReadMessageFiles(ctx context.Context, messageID, viewerID, ownerID int64) ([]*files.File, error)
	DeleteFiles(ctx context.Context, ownerID int64, ids []int64) error
}

type Application struct {
	publisher    ddd.EventPublisher[ddd.Event]
	filesRepo    FilesRepository
	messagesRepo MessagesRepository
}

func New(publisher ddd.EventPublisher[ddd.Event],
	filesRepo FilesRepository, messagesRepo MessagesRepository) *Application {
	return &Application{
		publisher:    publisher,
		filesRepo:    filesRepo,
		messagesRepo: messagesRepo,
	}
}

func (a *Application) SyncMessageFiles(ctx context.Context, id, userID int64, fileIDs []int64, private *bool) error {
	changed, err := a.messagesRepo.SyncMessageFiles(ctx, id, userID, fileIDs, private)
	if err != nil {
		return err
	}
	if private == nil || len(changed) == 0 {
		return nil
	}

	if *private {
		return a.PrivateFiles(ctx, userID, changed)
	}

	return a.PublishFiles(ctx, userID, changed)
}

func (a *Application) DeleteMessageFiles(ctx context.Context, id, userID int64) (err error) {
	slog.Debug("delete message files", slog.Int64("id", id), slog.Int64("user_id", userID))

	fileIDs, err := a.messagesRepo.ReadMessageFileIDs(ctx, id, userID)
	if err != nil {
		return err
	}

	if len(fileIDs) == 0 {
		return nil
	}

	return a.DeleteFiles(ctx, userID, fileIDs)
}

func (a *Application) ReadMessageFiles(ctx context.Context, id int64, userIDs []int64) ([]*files.File, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	// Messages sends the viewer first and the note owner last.
	return a.messagesRepo.ReadMessageFiles(ctx, id, viewerID(userIDs[0]), userIDs[len(userIDs)-1])
}

func (a *Application) PublishMessageFiles(ctx context.Context, userID int64, messageIDs []int64) error {
	return a.setMessageFilesPrivate(ctx, userID, messageIDs, false)
}

func (a *Application) PrivateMessageFiles(ctx context.Context, userID int64, messageIDs []int64) error {
	return a.setMessageFilesPrivate(ctx, userID, messageIDs, true)
}

func (a *Application) setMessageFilesPrivate(ctx context.Context, userID int64, messageIDs []int64, private bool) error {
	for _, messageID := range messageIDs {
		ids, err := a.messagesRepo.ReadMessageFileIDs(ctx, messageID, userID)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			continue
		}

		if private {
			err = a.PrivateFiles(ctx, userID, ids)
		} else {
			err = a.PublishFiles(ctx, userID, ids)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

func viewerID(userID int64) int64 {
	if userID == users.PublicUserID {
		return 0
	}

	return userID
}

func (a *Application) ReadBatchFiles(ctx context.Context, userID int64, ids []int64) (map[int64]*files.File, error) {
	list := make(map[int64]*files.File, len(ids))
	for _, id := range ids {
		file, err := a.filesRepo.GetMetaByID(ctx, id, viewerID(userID))
		if errors.Is(err, pgx.ErrNoRows) {
			list[id] = &files.File{Error: "file not found"}
			continue
		}
		if err != nil {
			return nil, err
		}

		list[id] = file
	}

	return list, nil
}

func (a *Application) ReadFile(ctx context.Context, id, userID int64, name string) (*files.File, error) {
	if name != "" {
		return a.filesRepo.GetMetaByName(ctx, name, viewerID(userID))
	}

	return a.filesRepo.GetMetaByID(ctx, id, viewerID(userID))
}

type FileWriter interface {
	io.Writer
	WriteMetadata(*files.File) error
}

func (a *Application) ReadFileStream(ctx context.Context, id, userID int64, name string, writer FileWriter) error {
	file, err := a.ReadFile(ctx, id, userID, name)
	if err != nil {
		return err
	}

	if err := writer.WriteMetadata(file); err != nil {
		return err
	}

	return a.filesRepo.ReadFile(ctx, file.Oid, writer)
}

func (a *Application) WriteFileStream(ctx context.Context, userID, id int64, private bool, name, description, mime string, reader io.Reader) (size int64, err error) {
	slog.Debug("write file stream",
		slog.Int64("user_id", userID),
		slog.Int64("id", id),
		slog.Bool("private", private),
		slog.String("name", name),
		slog.String("description", description),
		slog.String("mime", mime),
	)

	createdAt := time.Now().UTC().Format(time.RFC3339)
	updatedAt := time.Now().UTC().Format(time.RFC3339)

	size, err = a.filesRepo.SaveFile(ctx, reader, userID, id, private, name, description, mime, createdAt, updatedAt)
	if err != nil {
		return
	}

	event, err := domain.UploadFile(id, name, description, userID, private, mime, size, createdAt, updatedAt)
	if err != nil {
		return 0, err
	}

	return size, a.publisher.Publish(ctx, event)
}

func (a *Application) ListFiles(ctx context.Context, userID int64, limit, offset int32, ascending, private bool) (list []*files.File, isLastPage bool, err error) {
	slog.Debug("list files", slog.Int64("user_id", userID), slog.Int("limit", int(limit)), slog.Int("offset", int(offset)), slog.Bool("private", private))
	return a.filesRepo.ListFiles(ctx, userID, limit, offset, ascending, private && viewerID(userID) != 0)
}

func (a *Application) PublishFiles(ctx context.Context, userID int64, ids []int64) (err error) {
	slog.Debug("publish files", slog.Int64("user_id", userID), slog.String("ids", fmt.Sprintf("%v", ids)))

	updatedAt := time.Now().UTC().Format(time.RFC3339)

	event, err := domain.PublishFiles(userID, ids, updatedAt)
	if err != nil {
		return err
	}

	err = a.filesRepo.SetPrivate(ctx, userID, ids, false, updatedAt)
	if err != nil {
		return
	}

	return a.publisher.Publish(ctx, event)
}

func (a *Application) PrivateFiles(ctx context.Context, userID int64, ids []int64) (err error) {
	slog.Debug("private files", slog.Int64("user_id", userID), slog.String("ids", fmt.Sprintf("%v", ids)))

	updatedAt := time.Now().UTC().Format(time.RFC3339)

	event, err := domain.PrivateFiles(userID, ids, updatedAt)
	if err != nil {
		return err
	}

	err = a.filesRepo.SetPrivate(ctx, userID, ids, true, updatedAt)
	if err != nil {
		return
	}

	return a.publisher.Publish(ctx, event)
}

func (a *Application) DeleteFiles(ctx context.Context, userID int64, ids []int64) (err error) {
	slog.Debug("delete files", slog.Int64("user_id", userID), slog.String("ids", fmt.Sprintf("%v", ids)))

	event, err := domain.DeleteFiles(userID, ids)
	if err != nil {
		return err
	}

	err = a.filesRepo.DeleteFiles(ctx, userID, ids)
	if err != nil {
		return
	}

	err = a.messagesRepo.DeleteFiles(ctx, userID, ids)
	if err != nil {
		return
	}

	return a.publisher.Publish(ctx, event)
}
