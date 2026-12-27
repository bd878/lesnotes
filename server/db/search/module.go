package search

import (
	"context"
	"fmt"
	"os"

	"github.com/bd878/gallery/server/api"
	"github.com/bd878/gallery/server/api/search"
	"github.com/bd878/gallery/server/db/search/config"
	"github.com/bd878/gallery/server/db/search/internal/controller/distributed"
	"github.com/bd878/gallery/server/db/search/internal/handler/grpc"
	"github.com/bd878/gallery/server/db/search/internal/machine"
	"github.com/bd878/gallery/server/db/search/internal/repository/postgres"
	"github.com/bd878/gallery/server/internal/consensus/raft"
	"github.com/bd878/gallery/server/internal/system"
)

func Root(ctx context.Context, cfg config.Config, svc system.Service) (err error) {
	messagesRepo := postgres.NewMessagesRepository(svc.Pool(), "search.messages")
	filesRepo := postgres.NewFilesRepository(svc.Pool(), "search.files")
	translationsRepo := postgres.NewTranslationsRepository(svc.Pool(), "search.translations")
	dumper := postgres.NewDumper(svc.Pool(), "search.messages", "search.files", "search.translations")

	consensus, err := setupRaft(svc, cfg, messagesRepo, filesRepo, translationsRepo, dumper)
	if err != nil {
		return err
	}

	controller := application.New(consensus, messagesRepo, filesRepo, translationsRepo)

	handler := grpc.New(controller)

	search.RegisterSearchServer(svc.RPC(), handler)
	api.RegisterDistributedServer(svc.RPC(), handler)

	return nil
}

func setupRaft(svc system.Service, cfg config.Config, messagesRepo *postgres.MessagesRepository,
	filesRepo *postgres.FilesRepository, translationsRepo *postgres.TranslationsRepository, dumper *postgres.Dumper) (*raft.Distributed, error) {

	fsm := machine.New(messagesRepo, filesRepo, translationsRepo, dumper)

	consensus, err := raft.New(raft.Config{
		Bootstrap:    cfg.RaftBootstrap,
		NodeName:     cfg.NodeName,
		RaftLogLevel: cfg.RaftLogLevel,
		DataDir:      cfg.DataPath,
		Servers:      cfg.RaftServers,
	}, raft.NewStreamLayer(svc.RaftListener()), fsm)
	if err != nil {
		return nil, err
	}

	svc.Waiter().Add(consensus.WaitForSnapshotSignal)

	svc.Waiter().Add(func(ctx context.Context) error {
		<-ctx.Done()
		fmt.Fprintln(os.Stdout, "raft is about to leave")
		return consensus.Leave(consensus.NodeName())
	})

	return consensus, nil
}
