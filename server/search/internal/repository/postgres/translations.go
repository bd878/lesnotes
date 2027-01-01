package postgres

import (
	"context"
	"fmt"

	"github.com/bd878/gallery/server/internal/postgres"
)

type TranslationsRepository struct {
	tableName string
	db        postgres.DB
}

func NewTranslationsRepository(db postgres.DB, tableName string) *TranslationsRepository {
	return &TranslationsRepository{tableName: tableName, db: db}
}

func (r *TranslationsRepository) SaveTranslation(ctx context.Context, userID, messageID int64, lang, title, text string, createdAt, updatedAt string) (err error) {
	const query = "INSERT INTO %s(message_id, user_id, lang, title, text, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)"

	_, err = r.db.Exec(ctx, r.table(query), messageID, userID, lang, title, text, createdAt, updatedAt)

	return
}

func (r *TranslationsRepository) DeleteTranslation(ctx context.Context, messageID int64, lang string) (err error) {
	const query = "DELETE FROM %s WHERE message_id = $1 AND lang = $2"

	_, err = r.db.Exec(ctx, r.table(query), messageID, lang)

	return
}

func (r *TranslationsRepository) UpdateTranslation(ctx context.Context, messageID int64, lang string, title, text *string, updatedAt string) (err error) {
	const query = "UPDATE %s SET title = $3, text = $4, updated_at = $5 WHERE message_id = $1 AND lang = $2"

	_, err = r.db.Exec(ctx, r.table(query), messageID, lang, title, text, updatedAt)

	return
}

func (r TranslationsRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}
