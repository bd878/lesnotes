package files

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/files/internal/controller/application"
	"github.com/bd878/gallery/server/files/internal/handler/grpc"
	"github.com/bd878/gallery/server/files/internal/handler/stream"
	"github.com/bd878/gallery/server/files/internal/repository/postgres"
	"github.com/bd878/gallery/server/internal/am"
	"github.com/bd878/gallery/server/internal/ddd"
	"github.com/bd878/gallery/server/internal/jetstream"
	pg "github.com/bd878/gallery/server/internal/postgres"
	"github.com/bd878/gallery/server/internal/system"
	"github.com/bd878/gallery/server/internal/tm"
)

func Root(svc system.Service) error {
	js := jetstream.NewStream(svc.Config().NatsStream, svc.JS())
	pool := svc.Pool()

	newController := func(tx pgx.Tx) *application.Application {
		outbox := pg.NewOutboxStore(tx, "files_stream.outbox")
		events := am.RawMessageStreamWithMiddleware(js, tm.NewOutboxStreamMiddleware(outbox))
		dispatcher := ddd.NewEventDispatcher[ddd.Event]()
		stream.RegisterDomainEventHandlers(dispatcher, stream.NewDomainEventHandlers(am.NewEventStream(events)))

		filesRepo := postgres.NewFilesRepository(tx, "files.files")
		messagesRepo := postgres.NewMessagesRepository(tx, "files.messages", "files.files")
		return application.New(dispatcher, filesRepo, messagesRepo)
	}

	err := stream.RegisterIntegrationEventHandlersTx(js, pool, func(tx pgx.Tx) am.RawMessageHandler {
		return am.NewEventMessageHandler(stream.NewIntegrationEventHandlers(newController(tx)))
	})
	if err != nil {
		return err
	}

	controller := application.NewFilesControllerTx(pool, newController)
	handler := grpc.NewFilesHandler(controller)
	files.RegisterFilesServer(svc.RPC(), handler)

	outbox := pg.NewOutboxStore(pool, "files_stream.outbox")
	svc.Waiter().Add(func(ctx context.Context) error {
		return stream.RunOutbox(ctx, svc.JS(), outbox)
	})

	return nil
}
