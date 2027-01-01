package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/api/search"
	"github.com/bd878/gallery/server/internal/rpc"
)

func main() {
	conn, err := rpc.NewClient(
		os.Getenv("SEARCH_ADDR"),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}

	client := search.NewSearchClient(conn)

	pool, err := pgxpool.New(context.TODO(), os.Getenv("PG_CONN"))
	if err != nil {
		panic(err)
	}

	rows, err := pool.Query(context.TODO(), `
SELECT id, user_id, name, title, text, private, created_at, updated_at
FROM messages.messages
	`)

	defer rows.Close()
	if err != nil {
		panic(err)
	}

	list := make([]*messages.Message, 0)
	for rows.Next() {
		message := &messages.Message{}

		var createdAt, updatedAt time.Time

		err := rows.Scan(&message.Id, &message.UserId, &message.Name, &message.Title, &message.Text, &message.Private, &createdAt, &updatedAt)
		if err != nil {
			panic(err)
		}

		message.CreatedAt = createdAt.Format(time.RFC3339)
		message.UpdatedAt = updatedAt.Format(time.RFC3339)

		list = append(list, message)
	}

	if err = rows.Err(); err != nil {
		panic(err)
	}

	for _, message := range list {
		_, err := client.SaveMessage(context.TODO(), &search.SaveMessageRequest{
			Id:        message.Id,
			Text:      message.Text,
			Title:     message.Title,
			Name:      message.Name,
			UserId:    message.UserId,
			Private:   message.Private,
			CreatedAt: message.CreatedAt,
			UpdatedAt: message.UpdatedAt,
		})
		if err != nil {
			fmt.Fprintf(os.Stdout, "%v\n", err)
		}
	}
}
