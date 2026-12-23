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

func (r *MessagesRepository) Create(ctx context.Context, id int64, text string, title string, userID int64, private bool, name, createdAt, updatedAt string) (err error) {
	const query = "INSERT INTO %s(id, text, private, name, user_id, title, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)"

	_, err = r.pool.Exec(ctx, r.table(query), id, text, private, name, userID, title, createdAt, updatedAt)

	return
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

func (r *MessagesRepository) ReadByID(ctx context.Context, userIDs []int64, id int64) (message *messages.Message, err error) {
	message = &messages.Message{
		Id: id,
	}

	var createdAt, updatedAt *time.Time

	ids := "$2"
	for i := 1; i < len(userIDs); i++ {
		ids += fmt.Sprintf(",$%d", i+2)
	}

	list := make([]interface{}, len(userIDs))
	for i, id := range userIDs {
		list[i] = id
	}

	err = r.pool.QueryRow(ctx, r.table(`
SELECT user_id, created_at, updated_at, text, private, name, title FROM %s WHERE id = $1 AND deleted = false AND (user_id IN (`+ids+`) OR private = false)
`), append([]interface{}{id}, list...)...).Scan(&message.UserId, &createdAt, &updatedAt, &message.Text, &message.Private, &message.Name, &message.Title)
	if err != nil {
		return
	}

	message.CreatedAt = createdAt.Format(time.RFC3339)
	message.UpdatedAt = updatedAt.Format(time.RFC3339)

	return
}

func (r *MessagesRepository) ReadByName(ctx context.Context, userIDs []int64, name string) (message *messages.Message, err error) {
	message = &messages.Message{
		Name: name,
	}

	var createdAt, updatedAt *time.Time

	ids := "$2"
	for i := 1; i < len(userIDs); i++ {
		ids += fmt.Sprintf(",$%d", i+2)
	}

	list := make([]interface{}, len(userIDs))
	for i, id := range userIDs {
		list[i] = id
	}

	err = r.pool.QueryRow(ctx, r.table(`
SELECT id, user_id, created_at, updated_at, text, private, title FROM %s WHERE name = $1 AND deleted = false AND (user_id IN (`+ids+`) OR private = false)
`), append([]interface{}{name}, list...)...).Scan(&message.Id, &message.UserId, &createdAt, &updatedAt, &message.Text, &message.Private, &message.Title)
	if err != nil {
		return
	}

	message.CreatedAt = createdAt.Format(time.RFC3339)
	message.UpdatedAt = updatedAt.Format(time.RFC3339)

	return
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
SELECT m.id, m.user_id, m.name, m.private, m.title, m.text, m.created_at, m.updated_at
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
		message := &messages.Message{}
		var createdAt, updatedAt time.Time

		if err := rows.Scan(&message.Id, &message.UserId, &message.Name, &message.Private,
			&message.Title, &message.Text, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		message.CreatedAt = createdAt.Format(time.RFC3339)
		message.UpdatedAt = updatedAt.Format(time.RFC3339)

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
SELECT id, user_id, name, private, title, CASE WHEN title = '' THEN text ELSE '' END
FROM %s
WHERE deleted = false AND (user_id = $1 OR private = false)
  AND id = ANY($2::bigint[])
`

	rows, err := r.pool.Query(ctx, r.table(query), userID, messageIDs)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		message := &messages.TreeMessage{}

		if err := rows.Scan(&message.Id, &message.UserId, &message.Name, &message.Private,
			&message.Title, &message.Text); err != nil {
			return nil, err
		}

		list = append(list, message)
	}

	return list, rows.Err()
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
			err = tx.Rollback(ctx)
		default:
			err = tx.Commit(ctx)
		}
	}()

	var rows pgx.Rows

	query := `
SELECT id, user_id, name, text, private, created_at, updated_at, title FROM %s
WHERE user_id = $1 AND deleted = false ORDER BY created_at DESC LIMIT $2 OFFSET $3
`

	rows, err = tx.Query(ctx, r.table(query), userID, limit, offset)
	defer rows.Close()
	if err != nil {
		return
	}

	list = make([]*messages.Message, 0)
	for rows.Next() {
		message := &messages.Message{}

		var createdAt, updatedAt time.Time

		err = rows.Scan(&message.Id, &message.UserId, &message.Name, &message.Text, &message.Private, &createdAt, &updatedAt, &message.Title)
		if err != nil {
			return
		}

		message.CreatedAt = createdAt.Format(time.RFC3339)
		message.UpdatedAt = updatedAt.Format(time.RFC3339)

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
