package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/comments"
	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/api/translations"
)

type dumperPool interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Dumper struct {
	pool                  dumperPool
	messagesTableName     string
	translationsTableName string
	commentsTableName     string
	ctx                   context.Context
	cancel                context.CancelCauseFunc
	ch                    chan *messages.MessagesSnapshot
	wg                    sync.WaitGroup
}

func NewDumper(pool dumperPool, messagesTableName,
	translationsTableName, commentsTableName string) *Dumper {
	return &Dumper{
		pool:                  pool,
		messagesTableName:     messagesTableName,
		translationsTableName: translationsTableName,
		commentsTableName:     commentsTableName,
	}
}

func (r *Dumper) Open(ctx context.Context) {
	r.ctx, r.cancel = context.WithCancelCause(ctx)
	r.ch = make(chan *messages.MessagesSnapshot, 100)

	r.wg.Add(1)
	go r.runMessages()
	r.wg.Add(1)
	go r.runTranslations()
	r.wg.Add(1)
	go r.runComments()

	go func() {
		r.wg.Wait()
		close(r.ch)
	}()
}

func (r *Dumper) Read() (*messages.MessagesSnapshot, error) {
	select {
	case snapshot, ok := <-r.ch:
		if ok {
			return snapshot, nil
		}
	case <-r.ctx.Done():
	}

	// A failed query also closes the channel. Only a clean close is EOF.
	if err := context.Cause(r.ctx); err != nil {
		return nil, fmt.Errorf("dump message snapshot: %w", err)
	}
	return nil, io.EOF
}

func (r *Dumper) runMessages() {
	const query = `SELECT id, text, private, name, user_id, title, created_at, updated_at, deleted,
	parent_id, position, children_private FROM %s`

	defer r.wg.Done()
	defer slog.Debug("messages dump finished")

	rows, err := r.pool.Query(r.ctx, r.messagesTable(query))
	if err != nil {
		slog.Error(err.Error())
		r.cancel(err)
		return
	}

	defer rows.Close()

	for rows.Next() {
		message := &messages.MessageSnapshotItem{}

		var createdAt, updatedAt *time.Time
		err = rows.Scan(&message.Id, &message.Text, &message.Private, &message.Name,
			&message.UserId, &message.Title, &createdAt, &updatedAt, &message.Deleted,
			&message.ParentId, &message.Position, &message.ChildrenPrivate)
		if err != nil {
			slog.Error(err.Error())
			r.cancel(err)
			return
		}

		message.CreatedAt = createdAt.Format(time.RFC3339)
		message.UpdatedAt = updatedAt.Format(time.RFC3339)

		snapshot := &messages.MessagesSnapshot{
			Item: &messages.MessagesSnapshot_Message{
				Message: message,
			},
		}

		select {
		case <-r.ctx.Done():
			return
		case r.ch <- snapshot:
		}
	}

	if err := rows.Err(); err != nil {
		slog.Error(err.Error())
		r.cancel(err)
		return
	}
}

func (r *Dumper) runTranslations() {
	query := "SELECT message_id, lang, text, title, created_at, updated_at, deleted FROM %s"

	defer r.wg.Done()
	defer slog.Debug("translations dump finished")

	rows, err := r.pool.Query(r.ctx, r.translationsTable(query))
	if err != nil {
		slog.Error(err.Error())
		r.cancel(err)
		return
	}

	defer rows.Close()

	for rows.Next() {
		translation := &translations.TranslationSnapshotItem{}

		var createdAt, updatedAt *time.Time
		err = rows.Scan(&translation.Id, &translation.Lang, &translation.Text,
			&translation.Title, &createdAt, &updatedAt, &translation.Deleted)
		if err != nil {
			slog.Error(err.Error())
			r.cancel(err)
			return
		}

		translation.CreatedAt = createdAt.Format(time.RFC3339)
		translation.UpdatedAt = updatedAt.Format(time.RFC3339)

		snapshot := &messages.MessagesSnapshot{
			Item: &messages.MessagesSnapshot_Translation{
				Translation: translation,
			},
		}

		select {
		case <-r.ctx.Done():
			return
		case r.ch <- snapshot:
		}
	}

	if err := rows.Err(); err != nil {
		slog.Error(err.Error())
		r.cancel(err)
		return
	}
}

func (r *Dumper) runComments() {
	query := "SELECT id, message_id, user_id, text, metadata, created_at, updated_at FROM %s"

	defer r.wg.Done()
	defer slog.Debug("comments dump finished")

	rows, err := r.pool.Query(r.ctx, r.commentsTable(query))
	if err != nil {
		slog.Error(err.Error())
		r.cancel(err)
		return
	}

	defer rows.Close()

	for rows.Next() {
		comment := &comments.CommentSnapshotItem{}

		var createdAt, updatedAt time.Time
		err = rows.Scan(&comment.Id, &comment.MessageId, &comment.UserId, &comment.Text,
			&comment.Metadata, &createdAt, &updatedAt)
		if err != nil {
			slog.Error(err.Error())
			r.cancel(err)
			return
		}

		comment.CreatedAt = createdAt.Format(time.RFC3339)
		comment.UpdatedAt = updatedAt.Format(time.RFC3339)

		snapshot := &messages.MessagesSnapshot{
			Item: &messages.MessagesSnapshot_Comment{
				Comment: comment,
			},
		}

		select {
		case <-r.ctx.Done():
			return
		case r.ch <- snapshot:
		}
	}

	if err := rows.Err(); err != nil {
		slog.Error(err.Error())
		r.cancel(err)
		return
	}
}

func (r *Dumper) Close() error {
	slog.Debug("close dumper")
	r.cancel(nil)
	// Wait for the producers to exit even if Persist stopped reading early.
	for range r.ch {
	}
	return nil
}

type restoreTxKey struct{}

// WithRestoreTx replaces the entire Raft state or leaves the previous state intact.
func (r *Dumper) WithRestoreTx(ctx context.Context, restore func(context.Context) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		query := fmt.Sprintf("TRUNCATE TABLE %s, %s, %s", r.messagesTableName, r.translationsTableName, r.commentsTableName)
		if _, err := tx.Exec(ctx, query); err != nil {
			return fmt.Errorf("clear message snapshot tables: %w", err)
		}
		return restore(context.WithValue(ctx, restoreTxKey{}, tx))
	})
}

func (r *Dumper) Restore(ctx context.Context, snapshot *messages.MessagesSnapshot) (err error) {
	tx, ok := ctx.Value(restoreTxKey{}).(pgx.Tx)
	if !ok {
		return errors.New("message snapshot restore requires a transaction")
	}

	switch v := snapshot.Item.(type) {
	case *messages.MessagesSnapshot_Message:

		const query = `INSERT INTO %s(id, text, private, name, user_id, title, created_at, updated_at, deleted,
	parent_id, position, children_private)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

		_, err = tx.Exec(ctx, r.messagesTable(query), v.Message.Id, v.Message.Text, v.Message.Private,
			v.Message.Name, v.Message.UserId, v.Message.Title, v.Message.CreatedAt, v.Message.UpdatedAt, v.Message.Deleted,
			v.Message.ParentId, v.Message.Position, v.Message.ChildrenPrivate)

		return

	case *messages.MessagesSnapshot_Translation:

		query := "INSERT INTO %s(message_id, lang, text, title, created_at, updated_at, deleted) VALUES ($1,$2,$3,$4,$5,$6,$7)"

		_, err = tx.Exec(ctx, r.translationsTable(query), v.Translation.Id, v.Translation.Lang, v.Translation.Text,
			v.Translation.Title, v.Translation.CreatedAt, v.Translation.UpdatedAt, v.Translation.Deleted)

		return

	case *messages.MessagesSnapshot_Comment:

		query := "INSERT INTO %s(id, message_id, user_id, text, metadata, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7)"

		_, err = tx.Exec(ctx, r.commentsTable(query), v.Comment.Id, v.Comment.MessageId, v.Comment.UserId, v.Comment.Text,
			v.Comment.Metadata, v.Comment.CreatedAt, v.Comment.UpdatedAt)

		return

	default:
		return errors.New("unknown snapshot item")
	}
}

func (r *Dumper) messagesTable(query string) string {
	return fmt.Sprintf(query, r.messagesTableName)
}

func (r *Dumper) translationsTable(query string) string {
	return fmt.Sprintf(query, r.translationsTableName)
}

func (r *Dumper) commentsTable(query string) string {
	return fmt.Sprintf(query, r.commentsTableName)
}
