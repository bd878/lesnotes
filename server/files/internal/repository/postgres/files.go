package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/files/internal/domain"
)

type FilesRepository struct {
	tx        pgx.Tx
	tableName string
}

func NewFilesRepository(tx pgx.Tx, tableName string) *FilesRepository {
	return &FilesRepository{tx: tx, tableName: tableName}
}

func (r *FilesRepository) SaveFile(ctx context.Context, reader io.Reader, userID, id int64, private bool, name, description, mime, createdAt, updatedAt string) (int64, error) {
	const query = "INSERT INTO %s(id, owner_id, name, description, private, oid, mime, size, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)"

	objects := r.tx.LargeObjects()
	oid, err := objects.Create(ctx, 0)
	if err != nil {
		return 0, err
	}

	object, err := objects.Open(ctx, oid, pgx.LargeObjectModeWrite)
	if err != nil {
		return 0, err
	}

	size, err := io.Copy(object, reader)
	if err != nil {
		return 0, err
	}
	if err := object.Close(); err != nil {
		return 0, err
	}

	_, err = r.tx.Exec(ctx, r.table(query), id, userID, name, description, private, oid, mime, size, createdAt, updatedAt)
	return size, err
}

func scanFile(row pgx.Row) (*files.File, error) {
	file := &files.File{}
	var createdAt, updatedAt time.Time

	err := row.Scan(&file.Id, &file.UserId, &file.Name, &file.Description, &file.Private,
		&file.Oid, &file.Mime, &file.Size, &createdAt, &updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrFileNotFound
	}
	if err != nil {
		return nil, err
	}

	file.CreatedAt = createdAt.Format(time.RFC3339)
	file.UpdatedAt = updatedAt.Format(time.RFC3339)

	return file, nil
}

func (r *FilesRepository) GetMetaByID(ctx context.Context, id, viewerID int64) (*files.File, error) {
	const query = `
SELECT id, owner_id, name, description, private, oid, mime, size, created_at, updated_at
FROM %s WHERE id = $1 AND (NOT private OR owner_id = NULLIF($2::bigint, 0))
`

	return scanFile(r.tx.QueryRow(ctx, r.table(query), id, viewerID))
}

func (r *FilesRepository) GetMetaByName(ctx context.Context, name string, viewerID int64) (*files.File, error) {
	const query = `
SELECT id, owner_id, name, description, private, oid, mime, size, created_at, updated_at
FROM %s WHERE name = $1 AND (NOT private OR owner_id = NULLIF($2::bigint, 0))
ORDER BY (owner_id = $2) DESC, id LIMIT 1
`

	return scanFile(r.tx.QueryRow(ctx, r.table(query), name, viewerID))
}

func (r *FilesRepository) ListFiles(ctx context.Context, userID int64, limit, offset int32, ascending, private bool) ([]*files.File, bool, error) {
	const query = `
SELECT id, owner_id, name, description, private, 0, mime, size, created_at, updated_at
FROM %s WHERE owner_id = $1 AND ($2 OR NOT private)
ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4
`

	if limit < 0 {
		return nil, false, fmt.Errorf("invalid file limit %d", limit)
	}

	rows, err := r.tx.Query(ctx, r.table(query), userID, private, int64(limit)+1, offset)
	if err != nil {
		return nil, false, err
	}

	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*files.File, error) {
		return scanFile(row)
	})
	if err != nil {
		return nil, false, err
	}

	if len(list) > int(limit) {
		return list[:limit], false, nil
	}

	return list, true, nil
}

func (r *FilesRepository) ReadFile(ctx context.Context, oid int32, writer io.Writer) error {
	objects := r.tx.LargeObjects()
	object, err := objects.Open(ctx, uint32(oid), pgx.LargeObjectModeRead)
	if err != nil {
		return err
	}

	if _, err := io.Copy(writer, object); err != nil {
		return err
	}

	return object.Close()
}

func (r *FilesRepository) DeleteFiles(ctx context.Context, ownerID int64, ids []int64) error {
	const query = "DELETE FROM %s WHERE owner_id = $1 AND id = ANY($2::bigint[]) RETURNING oid"

	rows, err := r.tx.Query(ctx, r.table(query), ownerID, ids)
	if err != nil {
		return err
	}

	oids, err := pgx.CollectRows(rows, pgx.RowTo[int32])
	if err != nil {
		return err
	}
	if len(oids) != len(ids) {
		return domain.ErrFileNotFound
	}

	objects := r.tx.LargeObjects()
	for _, oid := range oids {
		if err := objects.Unlink(ctx, uint32(oid)); err != nil {
			return err
		}
	}

	return nil
}

func (r *FilesRepository) SetPrivate(ctx context.Context, userID int64, ids []int64, private bool, updatedAt string) error {
	const query = "UPDATE %s SET private = $3, updated_at = $4 WHERE owner_id = $1 AND id = ANY($2::bigint[])"

	tag, err := r.tx.Exec(ctx, r.table(query), userID, ids, private, updatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != int64(len(ids)) {
		return domain.ErrFileNotFound
	}

	return nil
}

func (r FilesRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}
