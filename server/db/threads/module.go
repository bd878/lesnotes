package threads

import (
	"context"
	"fmt"
	"os"

	"github.com/bd878/gallery/server/api"
	"github.com/bd878/gallery/server/api/threads"
	"github.com/bd878/gallery/server/db/threads/config"
	"github.com/bd878/gallery/server/db/threads/internal/controller/distributed"
	"github.com/bd878/gallery/server/db/threads/internal/handler/grpc"
	"github.com/bd878/gallery/server/db/threads/internal/machine"
	"github.com/bd878/gallery/server/db/threads/internal/repository/postgres"
	"github.com/bd878/gallery/server/internal/consensus/raft"
	"github.com/bd878/gallery/server/internal/system"
)

func Root(ctx context.Context, cfg config.Config, svc system.Service) (err error) {
	threadsRepo := postgres.NewThreadsRepository(svc.Pool(), "threads.threads")
	threadsDumper := postgres.NewDumper(svc.Pool(), "threads.threads")

	consensus, err := setupRaft(svc, cfg, threadsRepo, threadsDumper)
	if err != nil {
		return err
	}

	controller := application.New(consensus, threadsRepo)

	handler := grpc.New(controller)

	threads.RegisterThreadsServer(svc.RPC(), handler)
	api.RegisterDistributedServer(svc.RPC(), handler)

	return nil
}

func setupRaft(svc system.Service, cfg config.Config, threadsRepo *postgres.ThreadsRepository, dumper *postgres.Dumper) (*raft.Distributed, error) {
	fsm := machine.New(threadsRepo, dumper)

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
