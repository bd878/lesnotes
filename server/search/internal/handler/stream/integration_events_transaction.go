package stream

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	filesevents "github.com/bd878/gallery/server/files/pkg/events"
	"github.com/bd878/gallery/server/internal/am"
	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/tm"
	messageevents "github.com/bd878/gallery/server/messages/pkg"
)

type EventScope struct {
	Tx pgx.Tx
}

func RegisterIntegrationEventHandlersTx(js am.RawMessageStream, pool *pgxpool.Pool, container di.Container) (err error) {
	evtMsgHandler := am.RawMessageHandlerFunc(func(ctx context.Context, msg am.RawMessage) error {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			ctx := container.Scoped(ctx)
			di.Get(ctx, "eventScope").(*EventScope).Tx = tx

			inbox := di.Get(ctx, "inboxStore").(tm.InboxStore)
			if err := inbox.Save(ctx, msg); err != nil {
				return err
			}

			handler := di.Get(ctx, "integrationEventHandlers").(am.RawMessageHandler)
			return handler.HandleMessage(ctx, msg)
		})

		// A duplicate inbox insert aborts the transaction. Acknowledge it after rollback.
		var duplicate tm.ErrDuplicateMessage
		if errors.As(err, &duplicate) {
			return nil
		}

		return err
	})

	err = js.Subscribe(messageevents.MessagesChannel, evtMsgHandler, am.GroupName("search-messages"))
	if err != nil {
		return
	}

	err = js.Subscribe(filesevents.FilesChannel, evtMsgHandler, am.GroupName("search-files"))
	if err != nil {
		return
	}

	err = js.Subscribe(messageevents.TranslationsChannel, evtMsgHandler, am.GroupName("search-translations"))

	return
}
