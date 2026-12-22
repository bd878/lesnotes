package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/search"
)

type dumperPool interface {
	BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error)
}

type snapshotQuery struct {
	table string
	sql   string
	scan  func(pgx.Row) (*search.SearchSnapshot, error)
}

type Dumper struct {
	pool                  dumperPool
	messagesTableName     string
	filesTableName        string
	threadsTableName      string
	translationsTableName string

	ctx     context.Context
	readTx  pgx.Tx
	queries []snapshotQuery
	rows    pgx.Rows
}

func NewDumper(pool dumperPool, messagesTableName, filesTableName, threadsTableName, translationsTableName string) *Dumper {
	return &Dumper{
		pool:                  pool,
		messagesTableName:     messagesTableName,
		filesTableName:        filesTableName,
		threadsTableName:      threadsTableName,
		translationsTableName: translationsTableName,
	}
}

func (r *Dumper) Open(ctx context.Context) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return fmt.Errorf("begin search snapshot: %w", err)
	}

	r.ctx = ctx
	r.readTx = tx

	r.queries = []snapshotQuery{
		{
			table: r.messagesTableName,
			sql:   "SELECT id, user_id, name, text, title, private, created_at, updated_at FROM %s",
			scan:  scanMessage,
		},
		{
			table: r.filesTableName,
			sql:   "SELECT id, owner_id, name, mime, created_at, updated_at, size, private, description FROM %s",
			scan:  scanFile,
		},
		{
			table: r.threadsTableName,
			sql:   "SELECT id, user_id, parent_id, name, description, private, created_at, updated_at FROM %s",
			scan:  scanThread,
		},
		{
			table: r.translationsTableName,
			sql:   "SELECT message_id, user_id, lang, text, title, created_at, updated_at FROM %s",
			scan:  scanTranslation,
		},
	}

	// PostgreSQL fixes the view for all four tables at the first SELECT.
	if err := r.openQuery(); err != nil {
		if closeErr := r.Close(); closeErr != nil {
			return errors.Join(err, closeErr)
		}

		return err
	}

	return nil
}

func (r *Dumper) openQuery() error {
	q := r.queries[0]

	rows, err := r.readTx.Query(r.ctx, fmt.Sprintf(q.sql, q.table))
	if err != nil {
		return fmt.Errorf("query %s for search snapshot: %w", q.table, err)
	}

	r.rows = rows

	return nil
}

func (r *Dumper) Read() (*search.SearchSnapshot, error) {
	for r.rows != nil {
		q := r.queries[0]

		if r.rows.Next() {
			item, err := q.scan(r.rows)
			if err != nil {
				return nil, fmt.Errorf("scan %s for search snapshot: %w", q.table, err)
			}

			return item, nil
		}

		if err := r.rows.Err(); err != nil {
			return nil, fmt.Errorf("read %s for search snapshot: %w", q.table, err)
		}

		r.rows = nil
		r.queries = r.queries[1:]

		if len(r.queries) == 0 {
			err := r.readTx.Commit(r.ctx)
			r.readTx = nil

			if err != nil {
				return nil, fmt.Errorf("finish search snapshot: %w", err)
			}

			break
		}

		if err := r.openQuery(); err != nil {
			return nil, err
		}
	}

	return nil, io.EOF
}

func (r *Dumper) Close() error {
	r.ctx = nil
	r.queries = nil

	if r.rows != nil {
		r.rows.Close()
		r.rows = nil
	}

	if r.readTx == nil {
		return nil
	}

	err := r.readTx.Rollback(context.Background())
	r.readTx = nil

	return err
}

func scanMessage(row pgx.Row) (*search.SearchSnapshot, error) {
	message := &search.SearchMessageSnapshotItem{}
	var createdAt, updatedAt time.Time

	err := row.Scan(&message.Id, &message.UserId, &message.Name, &message.Text, &message.Title,
		&message.Private, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	message.CreatedAt = createdAt.Format(time.RFC3339Nano)
	message.UpdatedAt = updatedAt.Format(time.RFC3339Nano)

	return &search.SearchSnapshot{
		Item: &search.SearchSnapshot_Message{Message: message},
	}, nil
}

func scanFile(row pgx.Row) (*search.SearchSnapshot, error) {
	file := &search.SearchFileSnapshotItem{}
	var createdAt, updatedAt time.Time

	err := row.Scan(&file.Id, &file.UserId, &file.Name, &file.Mime, &createdAt, &updatedAt,
		&file.Size, &file.Private, &file.Description)
	if err != nil {
		return nil, err
	}

	file.CreatedAt = createdAt.Format(time.RFC3339Nano)
	file.UpdatedAt = updatedAt.Format(time.RFC3339Nano)

	return &search.SearchSnapshot{
		Item: &search.SearchSnapshot_File{File: file},
	}, nil
}

func scanThread(row pgx.Row) (*search.SearchSnapshot, error) {
	thread := &search.SearchThreadSnapshotItem{}
	var createdAt, updatedAt time.Time

	err := row.Scan(&thread.Id, &thread.UserId, &thread.ParentId, &thread.Name,
		&thread.Description, &thread.Private, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	thread.CreatedAt = createdAt.Format(time.RFC3339Nano)
	thread.UpdatedAt = updatedAt.Format(time.RFC3339Nano)

	return &search.SearchSnapshot{
		Item: &search.SearchSnapshot_Thread{Thread: thread},
	}, nil
}

func scanTranslation(row pgx.Row) (*search.SearchSnapshot, error) {
	translation := &search.SearchTranslationSnapshotItem{}
	var createdAt, updatedAt time.Time

	err := row.Scan(&translation.MessageId, &translation.UserId, &translation.Lang, &translation.Text,
		&translation.Title, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	translation.CreatedAt = createdAt.Format(time.RFC3339Nano)
	translation.UpdatedAt = updatedAt.Format(time.RFC3339Nano)

	return &search.SearchSnapshot{
		Item: &search.SearchSnapshot_Translation{Translation: translation},
	}, nil
}

type restoreTxKey struct{}

func (r *Dumper) WithRestoreTx(ctx context.Context, restore func(context.Context) error) error {
	return pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		query := fmt.Sprintf("TRUNCATE TABLE %s, %s, %s, %s", r.messagesTableName, r.filesTableName,
			r.threadsTableName, r.translationsTableName)

		if _, err := tx.Exec(ctx, query); err != nil {
			return fmt.Errorf("clear search tables for snapshot restore: %w", err)
		}

		return restore(context.WithValue(ctx, restoreTxKey{}, tx))
	})
}

func (r *Dumper) Restore(ctx context.Context, snapshot *search.SearchSnapshot) error {
	tx, ok := ctx.Value(restoreTxKey{}).(pgx.Tx)
	if !ok {
		return errors.New("search snapshot restore requires a transaction")
	}

	switch v := snapshot.GetItem().(type) {
	case *search.SearchSnapshot_Message:
		const query = "INSERT INTO %s(id, user_id, name, text, title, private, created_at, updated_at) " +
			"VALUES ($1,$2,$3,$4,$5,$6,$7,$8)"

		m := v.Message
		_, err := tx.Exec(ctx, fmt.Sprintf(query, r.messagesTableName), m.Id, m.UserId, m.Name,
			m.Text, m.Title, m.Private, m.CreatedAt, m.UpdatedAt)

		return err

	case *search.SearchSnapshot_File:
		const query = "INSERT INTO %s(id, owner_id, name, mime, created_at, updated_at, size, private, description) " +
			"VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)"

		f := v.File
		_, err := tx.Exec(ctx, fmt.Sprintf(query, r.filesTableName), f.Id, f.UserId, f.Name, f.Mime,
			f.CreatedAt, f.UpdatedAt, f.Size, f.Private, f.Description)

		return err

	case *search.SearchSnapshot_Thread:
		const query = "INSERT INTO %s(id, user_id, parent_id, name, description, private, created_at, updated_at) " +
			"VALUES ($1,$2,$3,$4,$5,$6,$7,$8)"

		t := v.Thread
		_, err := tx.Exec(ctx, fmt.Sprintf(query, r.threadsTableName), t.Id, t.UserId, t.ParentId,
			t.Name, t.Description, t.Private, t.CreatedAt, t.UpdatedAt)

		return err

	case *search.SearchSnapshot_Translation:
		const query = "INSERT INTO %s(message_id, user_id, lang, text, title, created_at, updated_at) " +
			"VALUES ($1,$2,$3,$4,$5,$6,$7)"

		t := v.Translation
		_, err := tx.Exec(ctx, fmt.Sprintf(query, r.translationsTableName), t.MessageId, t.UserId, t.Lang,
			t.Text, t.Title, t.CreatedAt, t.UpdatedAt)

		return err

	default:
		return errors.New("unknown search snapshot item")
	}
}
