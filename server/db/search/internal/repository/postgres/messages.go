package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bd878/gallery/server/api/search"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

type MessagesRepository struct {
	tableName string
	pool      *pgxpool.Pool
}

func NewMessagesRepository(pool *pgxpool.Pool, tableName string) *MessagesRepository {
	return &MessagesRepository{tableName: tableName, pool: pool}
}

func (r *MessagesRepository) SaveMessage(ctx context.Context, id, userID, parentID int64, name, title, text string, private, childrenPrivate bool, createdAt, updatedAt string) (err error) {
	const query = `
INSERT INTO %s(id, user_id, name, title, text, private, created_at, updated_at, parent_id, children_private)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (id) DO NOTHING
`

	_, err = r.pool.Exec(ctx, r.table(query), id, userID, name, title, text, private, createdAt, updatedAt, parentID, childrenPrivate)

	return
}

func (r *MessagesRepository) ChangeMessageParent(ctx context.Context, id, userID, parentID int64, updatedAt string) error {
	const query = "UPDATE %s SET parent_id = $3, updated_at = $4 WHERE user_id = $1 AND id = $2"

	_, err := r.pool.Exec(ctx, r.table(query), userID, id, parentID, updatedAt)

	return err
}

func (r *MessagesRepository) UpdateMessage(ctx context.Context, id, userID int64, name, title, text *string, updatedAt string) (err error) {
	const query = "UPDATE %s SET text = COALESCE($3, text), title = COALESCE($4, title), name = COALESCE($5, name), updated_at = $6 WHERE user_id = $1 AND id = $2"

	_, err = r.pool.Exec(ctx, r.table(query), userID, id, text, title, name, updatedAt)

	return
}

func (r *MessagesRepository) PublishMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) (err error) {
	for _, id := range ids {
		_, err = r.pool.Exec(ctx, r.table("UPDATE %s SET private = false, updated_at = $3 WHERE user_id = $1 AND id = $2"), userID, id, updatedAt)
		if err != nil {
			slog.Error(err.Error())
		}
	}

	return
}

func (r *MessagesRepository) PrivateMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) (err error) {
	for _, id := range ids {
		_, err = r.pool.Exec(ctx, r.table("UPDATE %s SET private = true, updated_at = $3 WHERE user_id = $1 AND id = $2"), userID, id, updatedAt)
		if err != nil {
			slog.Error(err.Error())
		}
	}

	return
}

func (r *MessagesRepository) DeleteMessage(ctx context.Context, id, userID int64) error {
	// Promote direct descendants in the same statement that removes their parent.
	const query = `
WITH removed AS (
	DELETE FROM %[1]s WHERE id = $1 AND user_id = $2
	RETURNING parent_id
)
UPDATE %[1]s m SET parent_id = removed.parent_id
FROM removed
WHERE m.parent_id = $1 AND m.user_id = $2
`

	_, err := r.pool.Exec(ctx, r.table(query), id, userID)

	return err
}

func (r *MessagesRepository) SearchSubtree(ctx context.Context, userID int64, substr string, parentID int64, name string, public int) ([]*search.SearchMessage, error) {
	// Traverse visible messages before filtering by text and privacy. UNION stops cycles.
	const query = `
WITH RECURSIVE subtree AS (
	SELECT id, user_id, children_private FROM %[1]s
	WHERE (($2::bigint <> 0 AND id = $2) OR ($2 = 0 AND name = $3))
		AND (user_id = $1 OR NOT private)
	UNION
	SELECT m.id, m.user_id, m.children_private FROM %[1]s m
	JOIN subtree p ON m.user_id = p.user_id AND m.parent_id = p.id
	WHERE m.user_id = $1 OR (NOT p.children_private AND NOT m.private)
)
SELECT m.id, m.user_id, m.name, m.text, m.private, m.created_at, m.updated_at, m.title
FROM %[1]s m JOIN subtree s ON s.id = m.id
WHERE m.name || ' ' || m.title || ' ' || m.text ILIKE $4
	AND ($5 = -1 OR m.private = ($5 = 0))
`

	var viewerID *int64
	if userID != users.PublicUserID {
		viewerID = &userID
	}

	rows, err := r.pool.Query(ctx, r.table(query), viewerID, parentID, name, "%"+substr+"%", public)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*search.SearchMessage, error) {
		message := &search.SearchMessage{}
		var createdAt, updatedAt time.Time

		err := row.Scan(&message.Id, &message.UserId, &message.Name, &message.Text,
			&message.Private, &createdAt, &updatedAt, &message.Title)
		if err != nil {
			return nil, err
		}

		message.CreatedAt = createdAt.Format(time.RFC3339)
		message.UpdatedAt = updatedAt.Format(time.RFC3339)

		return message, nil
	})
}

func (r *MessagesRepository) SearchUserMessages(ctx context.Context, userID int64, substr string, public int) (list []*search.SearchMessage, err error) {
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
			fmt.Fprintf(os.Stderr, "[SearchMessages]: rollback with error: %v\n", err)
			err = tx.Rollback(ctx)
		default:
			err = tx.Commit(ctx)
		}
	}()

	var rows pgx.Rows

	if public != -1 {
		var private bool
		if public == 0 {
			private = true
		} else {
			private = false
		}

		rows, err = tx.Query(ctx, r.table("SELECT id, name, title, text, private, created_at, updated_at FROM %s WHERE user_id = $1 AND private = $2 AND name || ' ' || title || ' ' || text ILIKE $3"), userID, private, "%"+substr+"%")
	} else {
		rows, err = tx.Query(ctx, r.table("SELECT id, name, title, text, private, created_at, updated_at FROM %s WHERE user_id = $1 AND name || ' ' || title || ' ' || text ILIKE $2"), userID, "%"+substr+"%")
	}

	defer rows.Close()
	if err != nil {
		return
	}

	list = make([]*search.SearchMessage, 0)
	for rows.Next() {
		var createdAt, updatedAt *time.Time

		message := &search.SearchMessage{
			UserId: userID,
		}

		err = rows.Scan(&message.Id, &message.Name, &message.Title, &message.Text, &message.Private, &createdAt, &updatedAt)
		if err != nil {
			return
		}

		message.CreatedAt = createdAt.Format(time.RFC3339)
		message.UpdatedAt = updatedAt.Format(time.RFC3339)

		list = append(list, message)
	}

	return
}

func (r MessagesRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}
