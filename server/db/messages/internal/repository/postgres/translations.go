package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bd878/gallery/server/api/translations"
)

type TranslationsRepository struct {
	tableName string
	pool      *pgxpool.Pool
}

func NewTranslationsRepository(pool *pgxpool.Pool, tableName string) *TranslationsRepository {
	return &TranslationsRepository{tableName: tableName, pool: pool}
}

func (r *TranslationsRepository) SaveTranslation(ctx context.Context, messageID int64, lang, title, text, createdAt, updatedAt string) (err error) {
	const query = "INSERT INTO %s(message_id, lang, title, text, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)"

	_, err = r.pool.Exec(ctx, r.table(query), messageID, lang, title, text, createdAt, updatedAt)

	return
}

func (r *TranslationsRepository) UpdateTranslation(ctx context.Context, messageID int64, lang string, title, text *string, updatedAt string) (err error) {
	const query = "UPDATE %s SET title = $3, text = $4, updated_at = $5 WHERE message_id = $1 AND lang = $2 AND deleted = false"

	_, err = r.pool.Exec(ctx, r.table(query), messageID, lang, title, text, updatedAt)

	return
}

func (r *TranslationsRepository) DeleteTranslation(ctx context.Context, messageID int64, lang string) (err error) {
	const query = "UPDATE %s SET deleted = true WHERE message_id = $1 AND lang = $2"

	_, err = r.pool.Exec(ctx, r.table(query), messageID, lang)

	return
}

func (r *TranslationsRepository) RestoreTranslation(ctx context.Context, messageID int64, lang string) (err error) {
	query := `
UPDATE %s SET deleted = false WHERE message_id = $1 AND lang = $2
`

	_, err = r.pool.Exec(ctx, r.table(query), messageID, lang)

	return
}

func (r *TranslationsRepository) ReadTranslation(ctx context.Context, messageID int64, lang string) (translation *translations.Translation, err error) {
	const query = "SELECT title, text, created_at, updated_at FROM %s WHERE message_id = $1 AND lang = $2 AND deleted = false"

	var createdAt, updatedAt time.Time

	translation = &translations.Translation{
		Id:        messageID,
		Lang:      lang,
	}

	err = r.pool.QueryRow(ctx, r.table(query), messageID, lang).Scan(&translation.Title, &translation.Text, &createdAt, &updatedAt)
	if err != nil {
		return
	}

	translation.CreatedAt = createdAt.Format(time.RFC3339)
	translation.UpdatedAt = updatedAt.Format(time.RFC3339)

	return
}

func (r *TranslationsRepository) ListTranslations(ctx context.Context, messageID int64) (list []*translations.Translation, err error) {
	const query = "SELECT lang, title, text, created_at, updated_at FROM %s WHERE message_id = $1 AND deleted = false"

	rows, err := r.pool.Query(ctx, r.table(query), messageID)
	defer rows.Close()
	if err != nil {
		return nil, err
	}

	list = make([]*translations.Translation, 0)
	for rows.Next() {
		translation := &translations.Translation{
			Id:  messageID,
		}

		var createdAt, updatedAt time.Time

		err = rows.Scan(&translation.Lang, &translation.Title, &translation.Text, &createdAt, &updatedAt)
		if err != nil {
			return
		}

		translation.CreatedAt = createdAt.Format(time.RFC3339)
		translation.UpdatedAt = updatedAt.Format(time.RFC3339)

		list = append(list, translation)
	}

	err = rows.Err()

	return
}

func (r *TranslationsRepository) ReadMessageTranslations(ctx context.Context, messageID int64) (previews []*translations.TranslationPreview, err error) {
	const query = "SELECT lang, title, created_at, updated_at FROM %s WHERE message_id = $1 AND deleted = false"

	rows, err := r.pool.Query(ctx, r.table(query), messageID)
	defer rows.Close()
	if err != nil {
		return nil, err
	}

	previews = make([]*translations.TranslationPreview, 0)
	for rows.Next() {
		preview := &translations.TranslationPreview{
			Id: messageID,
		}

		var createdAt, updatedAt time.Time

		err = rows.Scan(&preview.Lang, &preview.Title, &createdAt, &updatedAt)
		if err != nil {
			return
		}

		preview.CreatedAt = createdAt.Format(time.RFC3339)
		preview.UpdatedAt = updatedAt.Format(time.RFC3339)

		previews = append(previews, preview)
	}

	err = rows.Err()

	return
}

func (r *TranslationsRepository) DeleteMessageTranslations(ctx context.Context, messageID int64) (err error) {
	query := "UPDATE %s SET deleted = true WHERE message_id = $1"

	_, err = r.pool.Exec(ctx, r.table(query), messageID)

	return
}

func (r *TranslationsRepository) RestoreMessageTranslations(ctx context.Context, messageID int64) (err error) {
	query := "UPDATE %s SET deleted = false WHERE message_id = $1"

	_, err = r.pool.Exec(ctx, r.table(query), messageID)

	return
}

func (r TranslationsRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}
