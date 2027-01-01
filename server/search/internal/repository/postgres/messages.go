package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/internal/postgres"
	"github.com/bd878/gallery/server/search/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

type MessagesRepository struct {
	tableName string
	db        postgres.DB
}

func NewMessagesRepository(db postgres.DB, tableName string) *MessagesRepository {
	return &MessagesRepository{tableName: tableName, db: db}
}

func (r *MessagesRepository) SaveMessage(ctx context.Context, id, userID, parentID int64, name, title, text string, private, childrenPrivate bool, createdAt, updatedAt string) (err error) {
	const query = `
INSERT INTO %s(id, user_id, name, title, text, private, created_at, updated_at, parent_id, children_private)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (id) DO NOTHING
`

	_, err = r.db.Exec(ctx, r.table(query), id, userID, name, title, text, private, createdAt, updatedAt, parentID, childrenPrivate)

	return
}

func (r *MessagesRepository) ChangeMessageParent(ctx context.Context, id, userID, parentID int64, updatedAt string) error {
	const query = "UPDATE %s SET parent_id = $3, updated_at = $4 WHERE user_id = $1 AND id = $2"

	_, err := r.db.Exec(ctx, r.table(query), userID, id, parentID, updatedAt)

	return err
}

func (r *MessagesRepository) UpdateMessage(ctx context.Context, id, userID int64, name, title, text *string, updatedAt string) (err error) {
	const query = "UPDATE %s SET text = COALESCE($3, text), title = COALESCE($4, title), name = COALESCE($5, name), updated_at = $6 WHERE user_id = $1 AND id = $2"

	_, err = r.db.Exec(ctx, r.table(query), userID, id, text, title, name, updatedAt)

	return
}

func (r *MessagesRepository) PublishMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) (err error) {
	const query = "UPDATE %s SET private = false, updated_at = $3 WHERE user_id = $1 AND id = ANY($2::bigint[])"

	_, err = r.db.Exec(ctx, r.table(query), userID, ids, updatedAt)

	return
}

func (r *MessagesRepository) PrivateMessages(ctx context.Context, ids []int64, userID int64, updatedAt string) (err error) {
	const query = "UPDATE %s SET private = true, updated_at = $3 WHERE user_id = $1 AND id = ANY($2::bigint[])"

	_, err = r.db.Exec(ctx, r.table(query), userID, ids, updatedAt)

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

	_, err := r.db.Exec(ctx, r.table(query), id, userID)

	return err
}

func (r *MessagesRepository) SearchSubtree(ctx context.Context, userID int64, substr string, parentID int64, name string, public int32) ([]*model.Message, error) {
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

	rows, err := r.db.Query(ctx, r.table(query), viewerID, parentID, name, "%"+substr+"%", public)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, scanMessage)
}

func (r *MessagesRepository) SearchUserMessages(ctx context.Context, userID int64, substr string, public int32) ([]*model.Message, error) {
	const query = `
SELECT id, user_id, name, text, private, created_at, updated_at, title
FROM %s
WHERE user_id = $1 AND name || ' ' || title || ' ' || text ILIKE $2
	AND ($3 = -1 OR private = ($3 = 0))
`

	rows, err := r.db.Query(ctx, r.table(query), userID, "%"+substr+"%", public)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, scanMessage)
}

func scanMessage(row pgx.CollectableRow) (*model.Message, error) {
	message := &model.Message{}
	var createdAt, updatedAt time.Time

	err := row.Scan(&message.ID, &message.UserID, &message.Name, &message.Text,
		&message.Private, &createdAt, &updatedAt, &message.Title)
	if err != nil {
		return nil, err
	}

	message.CreatedAt = createdAt.Format(time.RFC3339)
	message.UpdatedAt = updatedAt.Format(time.RFC3339)

	return message, nil
}

func (r MessagesRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}
