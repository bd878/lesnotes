package main

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, os.Getenv("PG_CONN"))
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	const query = `
INSERT INTO search.messages (id, user_id, name, title, text, private, created_at, updated_at, parent_id, children_private)
SELECT id, user_id, name, title, text, private, created_at, updated_at, parent_id, children_private
FROM messages.messages
WHERE deleted = false
ON CONFLICT (id) DO NOTHING
`

	if _, err := pool.Exec(ctx, query); err != nil {
		panic(err)
	}
}
