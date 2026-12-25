package postgres

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bd878/gallery/server/api/messages"
)

type MessagesRepository struct {
	tableName string
	pool      *pgxpool.Pool
}

func NewMessagesRepository(pool *pgxpool.Pool, tableName string) *MessagesRepository {
	return &MessagesRepository{
		tableName: tableName,
		pool:      pool,
	}
}

func (r *MessagesRepository) Create(ctx context.Context, userID, id, parentID int64,
	text, title, name string, private, childrenPrivate bool, createdAt, updatedAt string) error {

	// Raft applies inserts in order. Leave room between siblings for later moves.
	const query = `
INSERT INTO %[1]s (id, user_id, parent_id, position, text, title, name, private, children_private, created_at, updated_at)
SELECT $1, $2, $3, (
	SELECT COALESCE(MAX(position), 0) + $11 FROM %[1]s
	WHERE user_id = $2 AND parent_id = $3 AND deleted = false
), $4, $5, $6, $7, $8, $9, $10
WHERE $3::bigint = 0 OR EXISTS (
	SELECT 1 FROM %[1]s WHERE user_id = $2 AND id = $3 AND deleted = false
)
`

	tag, err := r.pool.Exec(ctx, r.table(query), id, userID, parentID,
		text, title, name, private, childrenPrivate, createdAt, updatedAt, positionStep)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *MessagesRepository) Update(ctx context.Context, userID, id int64, text, title, name *string, updatedAt string) (err error) {
	const query = "UPDATE %s SET text = $3, title = $4, name = $5, updated_at = $6 WHERE user_id = $1 AND id = $2 AND deleted = false"

	_, err = r.pool.Exec(ctx, r.table(query), userID, id, text, title, name, updatedAt)

	return
}

func (r *MessagesRepository) RestoreMessage(ctx context.Context, userID, id int64) (err error) {
	query := `
UPDATE %s SET deleted = false
WHERE id = $1 AND user_id = $2
`

	_, err = r.pool.Exec(ctx, r.table(query), id, userID)

	return
}

func (r *MessagesRepository) DeleteMessage(ctx context.Context, userID, id int64) (err error) {
	query := `
UPDATE %s SET deleted = true
WHERE id = $1 AND user_id = $2
`

	_, err = r.pool.Exec(ctx, r.table(query), id, userID)

	return
}

func (r *MessagesRepository) Publish(ctx context.Context, userID int64, ids []int64, updatedAt string) (err error) {
	query := `
UPDATE %s SET private = false, updated_at = $3
WHERE user_id = $1 AND id = $2 AND deleted = false
`

	for _, id := range ids {
		_, err = r.pool.Exec(ctx, r.table(query), userID, id, updatedAt)
		if err != nil {
			return
		}
	}

	return
}

func (r *MessagesRepository) Private(ctx context.Context, userID int64, ids []int64, updatedAt string) (err error) {
	query := `
UPDATE %s SET private = true, updated_at = $3
WHERE user_id = $1 AND id = $2 AND deleted = false
`

	for _, id := range ids {
		_, err = r.pool.Exec(ctx, r.table(query), userID, id, updatedAt)
		if err != nil {
			return
		}
	}

	return
}

func (r *MessagesRepository) Read(ctx context.Context, userIDs []int64, id int64, name string) (message *messages.Message, err error) {
	if name != "" {
		return r.ReadByName(ctx, userIDs, name)
	}
	return r.ReadByID(ctx, userIDs, id)
}

func scanMessage(row pgx.Row) (*messages.Message, error) {
	message := &messages.Message{}
	var createdAt, updatedAt time.Time

	err := row.Scan(&message.Id, &message.UserId, &message.Name, &message.Private,
		&message.Title, &message.Text, &createdAt, &updatedAt,
		&message.ParentId, &message.Position, &message.ChildrenPrivate)
	if err != nil {
		return nil, err
	}

	message.CreatedAt = createdAt.Format(time.RFC3339)
	message.UpdatedAt = updatedAt.Format(time.RFC3339)

	return message, nil
}

func (r *MessagesRepository) ReadByID(ctx context.Context, userIDs []int64, id int64) (*messages.Message, error) {
	const query = `
SELECT id, user_id, name, private, title, text, created_at, updated_at,
	parent_id, position, children_private
FROM %s
WHERE id = $1 AND deleted = false AND (user_id = ANY($2) OR private = false)
`

	return scanMessage(r.pool.QueryRow(ctx, r.table(query), id, userIDs))
}

func (r *MessagesRepository) ReadByName(ctx context.Context, userIDs []int64, name string) (*messages.Message, error) {
	const query = `
SELECT id, user_id, name, private, title, text, created_at, updated_at,
	parent_id, position, children_private
FROM %s
WHERE name = $1 AND deleted = false AND (user_id = ANY($2) OR private = false)
`

	return scanMessage(r.pool.QueryRow(ctx, r.table(query), name, userIDs))
}

func (r *MessagesRepository) ReadMessageIDByName(ctx context.Context, userIDs []int64, name string) (int64, error) {
	const query = `
SELECT id FROM %s
WHERE deleted = false
  AND (user_id = ANY($1) OR private = false)
  AND name = $2
`

	var messageID int64
	err := r.pool.QueryRow(ctx, r.table(query), userIDs, name).Scan(&messageID)

	return messageID, err
}

func (r *MessagesRepository) ReadBatchMessages(ctx context.Context, userID int64, messageIDs []int64) ([]*messages.Message, error) {
	list := make([]*messages.Message, 0, len(messageIDs))
	if len(messageIDs) == 0 {
		return list, nil
	}

	const query = `
SELECT m.id, m.user_id, m.name, m.private, m.title, m.text, m.created_at, m.updated_at,
	m.parent_id, m.position, m.children_private
FROM %s m
JOIN unnest($2::bigint[]) WITH ORDINALITY AS x(id, ordering) ON m.id = x.id
WHERE m.deleted = false AND (m.user_id = $1 OR m.private = false)
ORDER BY x.ordering
`

	rows, err := r.pool.Query(ctx, r.table(query), userID, messageIDs)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		message, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}

		list = append(list, message)
	}

	return list, rows.Err()
}

func (r *MessagesRepository) ReadTreeMessages(ctx context.Context, userID int64, messageIDs []int64) ([]*messages.TreeMessage, error) {
	list := make([]*messages.TreeMessage, 0, len(messageIDs))
	if len(messageIDs) == 0 {
		return list, nil
	}

	// The tree uses the body as a label only when the title is empty.
	const query = `
SELECT id, user_id, name, private, title, CASE WHEN title = '' THEN text ELSE '' END,
	parent_id, position, children_private
FROM %s
WHERE deleted = false AND (user_id = $1 OR private = false)
  AND id = ANY($2::bigint[])
`

	rows, err := r.pool.Query(ctx, r.table(query), userID, messageIDs)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*messages.TreeMessage, error) {
		message := &messages.TreeMessage{}
		if err := row.Scan(&message.Id, &message.UserId, &message.Name, &message.Private,
			&message.Title, &message.Text, &message.ParentId, &message.Position, &message.ChildrenPrivate); err != nil {
			return nil, err
		}

		return message, nil
	})
}

func (r *MessagesRepository) DeleteUserMessages(ctx context.Context, userID int64) (err error) {
	var tx pgx.Tx
	tx, err = r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		p := recover()
		switch {
		case p != nil:
			_ = tx.Rollback(ctx)
			panic(p)
		case err != nil:
			fmt.Fprintf(os.Stderr, "[DeleteUserMessages]: rollback with error: %v\n", err)
			err = tx.Rollback(ctx)
		default:
			err = tx.Commit(ctx)
		}
	}()

	_, err = tx.Exec(ctx, r.table("UPDATE %s SET deleted = true WHERE user_id = $1"), userID)
	return
}

func (r *MessagesRepository) ReadMessages(ctx context.Context, userID int64, limit, offset int32) (list []*messages.Message, isLastPage bool, err error) {
	var tx pgx.Tx
	tx, err = r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return
	}
	defer func() {
		p := recover()
		switch {
		case p != nil:
			_ = tx.Rollback(ctx)
			panic(p)
		case err != nil:
			fmt.Fprintf(os.Stderr, "[ReadMessages]: rollback with error: %v\n", err)
			_ = tx.Rollback(ctx)
		default:
			err = tx.Commit(ctx)
		}
	}()

	var rows pgx.Rows

	query := `
SELECT id, user_id, name, private, title, text, created_at, updated_at,
	parent_id, position, children_private
FROM %s
WHERE user_id = $1 AND deleted = false ORDER BY created_at DESC LIMIT $2 OFFSET $3
`

	rows, err = tx.Query(ctx, r.table(query), userID, limit, offset)
	if err != nil {
		return
	}

	defer rows.Close()

	list = make([]*messages.Message, 0)
	for rows.Next() {
		var message *messages.Message
		message, err = scanMessage(rows)
		if err != nil {
			return
		}

		list = append(list, message)
	}

	if err = rows.Err(); err != nil {
		return
	}

	countQuery := `
SELECT COUNT(*) FROM %s
WHERE user_id = $1 AND deleted = false
`

	if int32(len(list)) < limit {
		isLastPage = true
	} else {
		var count int32
		err = tx.QueryRow(ctx, r.table(countQuery), userID).Scan(&count)
		if err != nil {
			return
		}

		if count <= offset+limit {
			isLastPage = true
		}
	}

	return
}

func (r MessagesRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}
