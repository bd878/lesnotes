package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/threads"
)

type dumperPool interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Dumper struct {
	pool             dumperPool
	threadsTableName string
	rows             pgx.Rows
}

func NewDumper(pool dumperPool, threadsTableName string) *Dumper {
	return &Dumper{
		pool:             pool,
		threadsTableName: threadsTableName,
	}
}

func (r *Dumper) Open(ctx context.Context) error {
	const query = "SELECT id, name, private, user_id, parent_id, next_id, prev_id, " +
		"created_at, updated_at, description, title, private_message, deleted FROM %s"
	rows, err := r.pool.Query(ctx, fmt.Sprintf(query, r.threadsTableName))
	if err != nil {
		return fmt.Errorf("query threads for snapshot: %w", err)
	}
	r.rows = rows
	return nil
}

func (r *Dumper) Read() (*threads.ThreadsSnapshot, error) {
	if !r.rows.Next() {
		if err := r.rows.Err(); err != nil {
			return nil, fmt.Errorf("read thread snapshot: %w", err)
		}
		return nil, io.EOF
	}

	thread := &threads.ThreadSnapshotItem{}
	var createdAt, updatedAt time.Time
	err := r.rows.Scan(&thread.Id, &thread.Name, &thread.Private, &thread.UserId,
		&thread.ParentId, &thread.NextId, &thread.PrevId, &createdAt, &updatedAt,
		&thread.Description, &thread.Title, &thread.PrivateMessage, &thread.Deleted)
	if err != nil {
		return nil, fmt.Errorf("scan thread snapshot: %w", err)
	}
	thread.CreatedAt = createdAt.Format(time.RFC3339Nano)
	thread.UpdatedAt = updatedAt.Format(time.RFC3339Nano)

	return &threads.ThreadsSnapshot{
		Item: &threads.ThreadsSnapshot_Thread{Thread: thread},
	}, nil
}

func (r *Dumper) Close() error {
	r.rows.Close()
	return nil
}

type restoreTxKey struct{}

// WithRestoreTx replaces all threads together so a failed restore preserves the previous list.
func (r *Dumper) WithRestoreTx(ctx context.Context, restore func(context.Context) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s", r.threadsTableName)); err != nil {
			return fmt.Errorf("clear threads for snapshot restore: %w", err)
		}
		return restore(context.WithValue(ctx, restoreTxKey{}, tx))
	})
}

func (r *Dumper) Restore(ctx context.Context, snapshot *threads.ThreadsSnapshot) error {
	tx, ok := ctx.Value(restoreTxKey{}).(pgx.Tx)
	if !ok {
		return errors.New("thread snapshot restore requires a transaction")
	}
	thread := snapshot.GetThread()
	if thread == nil {
		return errors.New("missing thread in snapshot record")
	}

	const query = "INSERT INTO %s(id, name, private, user_id, parent_id, next_id, prev_id, " +
		"created_at, updated_at, description, title, private_message, deleted) " +
		"VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)"
	_, err := tx.Exec(ctx, fmt.Sprintf(query, r.threadsTableName), thread.Id, thread.Name, thread.Private,
		thread.UserId, thread.ParentId, thread.NextId, thread.PrevId, thread.CreatedAt, thread.UpdatedAt,
		thread.Description, thread.Title, thread.PrivateMessage, thread.Deleted)
	return err
}
