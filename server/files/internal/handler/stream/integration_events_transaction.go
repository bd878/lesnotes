package stream

import (
	"context"

	"github.com/bd878/gallery/server/internal/am"
	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
	"github.com/bd878/gallery/server/internal/tm"
)

func RegisterIntegrationEventHandlersTx(js am.RawMessageSubscriber, container di.Container) error {
	handler := am.RawMessageHandlerFunc(func(ctx context.Context, msg am.RawMessage) error {
		err := postgres.WithTx(ctx, container, msg.MessageName(), func(ctx context.Context) error {
			inbox := di.Get(ctx, "inboxStore").(tm.InboxStore)
			if err := inbox.Save(ctx, msg); err != nil {
				return err
			}

			handlers := di.Get(ctx, "integrationEventHandlers").(am.RawMessageHandler)
			return handlers.HandleMessage(ctx, msg)
		})

		// Only acknowledge a duplicate inbox entry after the transaction rolls back.
		if err == tm.ErrDuplicateMessage(msg.ID()) {
			return nil
		}

		return err
	})

	return RegisterIntegrationEventHandlers(js, handler)
}
