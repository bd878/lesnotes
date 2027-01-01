package search

import (
	"github.com/bd878/gallery/server/api/search"
	"github.com/bd878/gallery/server/db/search/internal/handler/grpc"
	"github.com/bd878/gallery/server/db/search/internal/repository/postgres"
	"github.com/bd878/gallery/server/internal/system"
)

func Root(svc system.Service) {
	messagesRepo := postgres.NewMessagesRepository(svc.Pool(), "search.messages")
	filesRepo := postgres.NewFilesRepository(svc.Pool(), "search.files")
	translationsRepo := postgres.NewTranslationsRepository(svc.Pool(), "search.translations")

	handler := grpc.New(messagesRepo, filesRepo, translationsRepo)

	search.RegisterSearchServer(svc.RPC(), handler)
}
