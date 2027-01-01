package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/files/internal/domain"
)

type MessagesRepository struct {
	tx             pgx.Tx
	tableName      string
	filesTableName string
}

func NewMessagesRepository(tx pgx.Tx, tableName, filesTableName string) *MessagesRepository {
	return &MessagesRepository{tx: tx, tableName: tableName, filesTableName: filesTableName}
}

// SyncMessageFiles returns only new attachments whose visibility differs from the note.
func (r *MessagesRepository) SyncMessageFiles(ctx context.Context, messageID, userID int64, fileIDs []int64, private *bool) ([]int64, error) {
	const detach = `
DELETE FROM %s WHERE message_id = $1 AND user_id = $2
	AND file_id <> ALL(COALESCE($3::bigint[], '{}'))
`

	if _, err := r.tx.Exec(ctx, fmt.Sprintf(detach, r.tableName), messageID, userID, fileIDs); err != nil {
		return nil, err
	}

	if len(fileIDs) == 0 {
		return nil, nil
	}

	// Keep existing links so editing a note preserves individual file privacy settings.
	const attach = `
WITH owned AS (
	SELECT id, private FROM %s
	WHERE owner_id = $2 AND id = ANY($3::bigint[])
	ORDER BY id FOR UPDATE
), added AS (
	INSERT INTO %s(file_id, message_id, user_id)
	SELECT id, $1, $2 FROM owned
	ON CONFLICT (file_id, message_id) DO NOTHING
	RETURNING file_id
)
SELECT COUNT(*), ARRAY(
	SELECT a.file_id FROM added a JOIN owned f ON f.id = a.file_id
	WHERE f.private <> $4
)
FROM owned
`

	var count int
	var changed []int64
	err := r.tx.QueryRow(ctx, fmt.Sprintf(attach, r.filesTableName, r.tableName), messageID, userID, fileIDs, private).Scan(&count, &changed)
	if err != nil {
		return nil, err
	}
	if count != len(fileIDs) {
		return nil, domain.ErrFileNotFound
	}

	return changed, nil
}

func (r *MessagesRepository) ReadMessageFileIDs(ctx context.Context, messageID, ownerID int64) ([]int64, error) {
	const query = `
SELECT f.id FROM %s m JOIN %s f ON f.id = m.file_id AND f.owner_id = m.user_id
WHERE m.message_id = $1 AND m.user_id = $2
ORDER BY f.id FOR UPDATE OF f
`

	rows, err := r.tx.Query(ctx, fmt.Sprintf(query, r.tableName, r.filesTableName), messageID, ownerID)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func (r *MessagesRepository) ReadMessageFiles(ctx context.Context, messageID, viewerID, ownerID int64) ([]*files.File, error) {
	const query = `
SELECT f.id, f.owner_id, f.name, f.description, f.private, 0, f.mime, f.size, f.created_at, f.updated_at
FROM %s m JOIN %s f ON f.id = m.file_id AND f.owner_id = m.user_id
WHERE m.message_id = $1 AND m.user_id = $2 AND (NOT f.private OR f.owner_id = NULLIF($3::bigint, 0))
`

	rows, err := r.tx.Query(ctx, fmt.Sprintf(query, r.tableName, r.filesTableName), messageID, ownerID, viewerID)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*files.File, error) {
		return scanFile(row)
	})
}

func (r *MessagesRepository) DeleteFiles(ctx context.Context, ownerID int64, ids []int64) error {
	const query = "DELETE FROM %s WHERE user_id = $1 AND file_id = ANY($2::bigint[])"

	_, err := r.tx.Exec(ctx, fmt.Sprintf(query, r.tableName), ownerID, ids)
	return err
}
