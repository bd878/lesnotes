package stream

import (
	"context"

	"github.com/bd878/gallery/server/internal/am"
	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
	"github.com/bd878/gallery/server/internal/tm"
	"github.com/bd878/gallery/server/users/pkg/events"
)

func RegisterIntegrationEventHandlersTx(c di.Container) error {
	evtMsgHandler := am.RawMessageHandlerFunc(func(ctx context.Context, msg am.RawMessage) error {
		err := postgres.WithTx(ctx, c, msg.MessageName(), func(ctx context.Context) error {
			evtHandlers := am.RawMessageHandlerWithMiddleware(
				am.NewEventMessageHandler(
					di.Get(ctx, "integrationEventHandlers").(am.MessageHandler[am.EventMessage]),
				),
				di.Get(ctx, "inboxMiddleware").(am.RawMessageHandlerMiddleware),
			)

			return evtHandlers.HandleMessage(ctx, msg)
		})

		if err == tm.ErrDuplicateMessage(msg.ID()) {
			return nil
		}

		return err
	})

	js := c.Get("js").(am.RawMessageStream)

	return js.Subscribe(events.UsersChannel, evtMsgHandler, am.GroupName("messages-users"))
}
