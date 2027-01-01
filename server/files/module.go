package files

import (
	"context"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/api/sessions"
	"github.com/bd878/gallery/server/api/users"
	"github.com/bd878/gallery/server/files/config"
	"github.com/bd878/gallery/server/files/internal/controller/application"
	grpchandler "github.com/bd878/gallery/server/files/internal/handler/grpc"
	httphandler "github.com/bd878/gallery/server/files/internal/handler/http"
	"github.com/bd878/gallery/server/files/internal/handler/stream"
	"github.com/bd878/gallery/server/files/internal/repository/postgres"
	"github.com/bd878/gallery/server/internal/am"
	"github.com/bd878/gallery/server/internal/ddd"
	"github.com/bd878/gallery/server/internal/di"
	sessionsgateway "github.com/bd878/gallery/server/internal/gateway/sessions"
	usersgateway "github.com/bd878/gallery/server/internal/gateway/users"
	"github.com/bd878/gallery/server/internal/jetstream"
	httpmiddleware "github.com/bd878/gallery/server/internal/middleware/http"
	pg "github.com/bd878/gallery/server/internal/postgres"
	"github.com/bd878/gallery/server/internal/rpc"
	"github.com/bd878/gallery/server/internal/system"
	"github.com/bd878/gallery/server/internal/tm"
	usermodel "github.com/bd878/gallery/server/users/pkg/model"
)

func Root(cfg config.Config, svc system.Service) error {
	container := di.New()

	container.AddSingleton("sessionsConn", func(c di.Container) (any, error) {
		return rpc.NewClient(
			cfg.SessionsServiceAddr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
	})
	container.AddSingleton("usersConn", func(c di.Container) (any, error) {
		return rpc.NewClient(
			cfg.UsersServiceAddr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
	})
	container.AddSingleton("usersClient", func(c di.Container) (any, error) {
		client := users.NewUsersClient(c.Get("usersConn").(*grpc.ClientConn))
		return client, nil
	})
	container.AddSingleton("sessionsClient", func(c di.Container) (any, error) {
		client := sessions.NewSessionsClient(c.Get("sessionsConn").(*grpc.ClientConn))
		return client, nil
	})

	container.AddSingleton("db", func(c di.Container) (any, error) {
		return svc.Pool(), nil
	})
	container.AddSingleton("js", func(c di.Container) (any, error) {
		js := jetstream.NewStream(svc.Config().NatsStream, svc.JS())
		return js, nil
	})

	container.AddScoped("tx", pg.NewTransaction)
	container.AddScoped("inboxStore", func(c di.Container) (any, error) {
		tx := c.Get("tx").(pgx.Tx)
		return pg.NewInboxStore(tx, "files_stream.inbox"), nil
	})
	container.AddScoped("outboxStore", func(c di.Container) (any, error) {
		tx := c.Get("tx").(pgx.Tx)
		return pg.NewOutboxStore(tx, "files_stream.outbox"), nil
	})
	container.AddScoped("filesRepo", func(c di.Container) (any, error) {
		tx := c.Get("tx").(pgx.Tx)
		return postgres.NewFilesRepository(tx, "files.files"), nil
	})
	container.AddScoped("messagesRepo", func(c di.Container) (any, error) {
		tx := c.Get("tx").(pgx.Tx)
		return postgres.NewMessagesRepository(tx, "files.messages", "files.files"), nil
	})
	container.AddScoped("dispatcher", func(c di.Container) (any, error) {
		js := c.Get("js").(am.RawMessageStream)
		outbox := c.Get("outboxStore").(tm.OutboxStore)
		events := am.RawMessageStreamWithMiddleware(js, tm.NewOutboxStreamMiddleware(outbox))
		dispatcher := ddd.NewEventDispatcher[ddd.Event]()
		stream.RegisterDomainEventHandlers(dispatcher, stream.NewDomainEventHandlers(am.NewEventStream(events)))

		return dispatcher, nil
	})
	container.AddScoped("controller", func(c di.Container) (any, error) {
		return application.New(
			c.Get("dispatcher").(ddd.EventPublisher[ddd.Event]),
			c.Get("filesRepo").(application.FilesRepository),
			c.Get("messagesRepo").(application.MessagesRepository),
		), nil
	})
	container.AddScoped("integrationEventHandlers", func(c di.Container) (any, error) {
		controller := c.Get("controller").(*application.Application)
		return am.NewEventMessageHandler(stream.NewIntegrationEventHandlers(controller)), nil
	})

	js := container.Get("js").(am.RawMessageStream)

	if err := stream.RegisterIntegrationEventHandlersTx(js, container); err != nil {
		return err
	}

	startOutboxProcessor(svc, container)

	controller := application.NewFilesControllerTx(container)
	files.RegisterFilesServer(svc.RPC(), grpchandler.NewFilesHandler(controller))

	middleware := httpmiddleware.NewBuilder().WithLog(httpmiddleware.Log)

	usersGateway := usersgateway.New(container)
	sessionsGateway := sessionsgateway.New(container)
	middleware = middleware.WithAuth(httpmiddleware.AuthBuilder(usersGateway, sessionsGateway, usermodel.PublicUserID))

	handler := httphandler.New(controller)
	mux := svc.ServeMux()

	mux.Handle("GET /files/v1/download", middleware.Build(handler.DownloadFile))
	mux.Handle("GET /files/v1/read/{id}", middleware.Build(handler.ReadFile))
	mux.Handle("POST /files/v1/upload", middleware.Build(handler.UploadFile))

	middleware.NoAuth()
	mux.Handle("GET /liveness", middleware.Build(handler.GetStatus))

	middleware.NoAuth().WithAuth(httpmiddleware.TokenAuthBuilder(usersGateway, sessionsGateway, usermodel.PublicUserID))
	mux.Handle("POST /files/v2/read_meta", middleware.Build(handler.ReadFileMetaJsonAPI))
	mux.Handle("POST /files/v2/upload", middleware.Build(handler.UploadFileJsonAPI))
	mux.Handle("DELETE /files/v2/delete", middleware.Build(handler.DeleteFileJsonAPI))
	mux.Handle("POST /files/v2/list", middleware.Build(handler.ListFilesJsonAPI))
	mux.Handle("POST /files/v2/publish", middleware.Build(handler.PublishFileJsonAPI))
	mux.Handle("POST /files/v2/private", middleware.Build(handler.PrivateFileJsonAPI))

	return nil
}

func startOutboxProcessor(svc system.Service, container di.Container) {
	db := container.Get("db").(pg.DB)
	outbox := pg.NewOutboxStore(db, "files_stream.outbox")
	svc.Waiter().Add(func(ctx context.Context) error {
		return stream.RunOutbox(ctx, svc.JS(), outbox)
	})
}
