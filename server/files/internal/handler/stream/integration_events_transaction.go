package stream

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bd878/gallery/server/internal/am"
	"github.com/bd878/gallery/server/internal/postgres"
	"github.com/bd878/gallery/server/internal/tm"
)

func RegisterIntegrationEventHandlersTx(js am.RawMessageSubscriber, pool *pgxpool.Pool, newHandler func(pgx.Tx) am.RawMessageHandler) error {
	handler := am.RawMessageHandlerFunc(func(ctx context.Context, msg am.RawMessage) error {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			inbox := postgres.NewInboxStore(tx, "files_stream.inbox")
			if err := inbox.Save(ctx, msg); err != nil {
				return err
			}

			return newHandler(tx).HandleMessage(ctx, msg)
		})

		// Only acknowledge a duplicate inbox entry after the transaction rolls back.
		if errors.Is(err, tm.ErrDuplicateMessage(msg.ID())) {
			return nil
		}

		return err
	})

	return RegisterIntegrationEventHandlers(js, handler)
}
