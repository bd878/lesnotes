package main

import (
	"flag"
	"fmt"
	"os"
	"database/sql"

	"github.com/bd878/gallery/server/internal/system"
	"github.com/bd878/gallery/server/db/messages"
	"github.com/bd878/gallery/server/db/messages/config"
	"github.com/bd878/gallery/server/db/messages/migrations"
)

func init() {
	flag.Usage = func() {
		fmt.Printf("Usage: %s config\n", os.Args[0])
	}
}

func main() {
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	cfg := config.Load(flag.Arg(0))

	s, err := system.NewSystem(system.Config{
		RpcAddr:        cfg.RpcAddr,
		NodeName:       cfg.NodeName,
		LogLevel:       cfg.LogLevel,
		SkipCaller:     1,
		PGConn:         cfg.PGConn,
		GooseTableName: cfg.GooseTableName,
	})
	if err != nil {
		panic(err)
	}

	defer func(db *sql.DB) {
		if err := db.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "failed to close db", err)
		}
	}(s.DB())

	err = s.MigrateDB(migrations.FS)
	if err != nil {
		panic(err)
	}

	err = messages.Root(s.Waiter().Context(), cfg, s)
	if err != nil {
		fmt.Fprintf(os.Stderr, "server exited %v\n", err)
		panic(err)
	}

	// Preserve the existing schema if Raft could not restore its snapshot.
	defer func() {
		if err := s.ResetDB(); err != nil {
			fmt.Fprintln(os.Stderr, "failed to reset db", err)
		}
	}()

	fmt.Println("starting messages db")
	defer fmt.Println("stopped messages db")

	s.Waiter().Add(
		s.WaitForPool,
		s.WaitForMux,
		s.WaitForRPC,
	)

	if err = s.Waiter().Wait(); err != nil {
		fmt.Fprintln(os.Stderr, "waiter exited with error", err)
	}
}
