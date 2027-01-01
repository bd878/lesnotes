package search

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/bd878/gallery/server/internal/am"
	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/jetstream"
	pg "github.com/bd878/gallery/server/internal/postgres"
	"github.com/bd878/gallery/server/internal/rpc"

	"github.com/bd878/gallery/server/api/sessions"
	"github.com/bd878/gallery/server/api/users"
	"github.com/bd878/gallery/server/internal/system"
	"github.com/bd878/gallery/server/search/config"
	"github.com/bd878/gallery/server/search/internal/handler/stream"
	"github.com/bd878/gallery/server/search/internal/repository/postgres"

	sessionsgateway "github.com/bd878/gallery/server/internal/gateway/sessions"
	usersgateway "github.com/bd878/gallery/server/internal/gateway/users"
	httpmiddleware "github.com/bd878/gallery/server/internal/middleware/http"
	controller "github.com/bd878/gallery/server/search/internal/controller/service"
	httphandler "github.com/bd878/gallery/server/search/internal/handler/http"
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

	container.AddScoped("eventScope", func(c di.Container) (any, error) {
		return &stream.EventScope{}, nil
	})
	container.AddScoped("inboxStore", func(c di.Container) (any, error) {
		tx := c.Get("eventScope").(*stream.EventScope).Tx
		return pg.NewInboxStore(tx, "search_stream.inbox"), nil
	})
	container.AddScoped("messagesRepo", func(c di.Container) (any, error) {
		tx := c.Get("eventScope").(*stream.EventScope).Tx
		return postgres.NewMessagesRepository(tx, "search.messages"), nil
	})
	container.AddScoped("filesRepo", func(c di.Container) (any, error) {
		tx := c.Get("eventScope").(*stream.EventScope).Tx
		return postgres.NewFilesRepository(tx, "search.files"), nil
	})
	container.AddScoped("translationsRepo", func(c di.Container) (any, error) {
		tx := c.Get("eventScope").(*stream.EventScope).Tx
		return postgres.NewTranslationsRepository(tx, "search.translations"), nil
	})
	container.AddScoped("integrationEventHandlers", func(c di.Container) (any, error) {
		handler := stream.NewIntegrationEventHandlers(
			c.Get("messagesRepo").(stream.MessagesRepository),
			c.Get("filesRepo").(stream.FilesRepository),
			c.Get("translationsRepo").(stream.TranslationsRepository),
		)

		return am.NewEventMessageHandler(handler), nil
	})

	middleware := httpmiddleware.NewBuilder().WithLog(httpmiddleware.Log)

	usersGateway := usersgateway.New(container)
	sessionsGateway := sessionsgateway.New(container)

	pool := container.Get("db").(*pgxpool.Pool)
	js := container.Get("js").(am.RawMessageStream)

	if err := stream.RegisterIntegrationEventHandlersTx(js, pool, container); err != nil {
		return err
	}

	messages := postgres.NewMessagesRepository(pool, "search.messages")
	ctrl := controller.New(messages)
	handler := httphandler.New(ctrl)

	middleware = middleware.WithAuth(httpmiddleware.AuthBuilder(usersGateway, sessionsGateway, usermodel.PublicUserID))
	svc.ServeMux().Handle("/search/v1/messages", middleware.Build(handler.SearchMessages))
	svc.ServeMux().Handle("/search/v1/files", middleware.Build(handler.SearchFiles))
	// TODO: search translations

	middleware.NoAuth()
	svc.ServeMux().Handle("/liveness", middleware.Build(handler.GetStatus))

	middleware.WithAuth(httpmiddleware.TokenAuthBuilder(usersGateway, sessionsGateway, usermodel.PublicUserID))
	svc.ServeMux().Handle("/search/v2/messages", middleware.Build(handler.SearchMessagesJsonAPI))
	svc.ServeMux().Handle("/search/v2/files", middleware.Build(handler.SearchFilesJsonAPI))

	return nil
}
