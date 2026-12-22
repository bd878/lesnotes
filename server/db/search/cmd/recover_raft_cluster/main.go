package main

import (
	"context"
	"fmt"
	"flag"
	"time"
	"net"
	"io"
	"os"
	"bytes"
	"database/sql"
	"path/filepath"
	"github.com/soheilhy/cmux"
	"github.com/pressly/goose/v3"
	raftboltdb "github.com/hashicorp/raft-boltdb"
	hclog "github.com/hashicorp/go-hclog"
	"github.com/hashicorp/raft"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/bd878/gallery/server/db/search/migrations"
	"github.com/bd878/gallery/server/db/search/internal/machine"
	"github.com/bd878/gallery/server/db/search/internal/repository/postgres"
)

func init() {
	flag.Usage = func() {
		fmt.Printf("Usage: %s myNodename myAddr:myPort\n", os.Args[0])
	}
}

func main() {
	flag.Parse()

	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(1)
	}

	fmt.Fprintf(os.Stdout, "myNodename = %s, myAddr:myPort = %s\n", flag.Arg(0), flag.Arg(1))

	myAddr := flag.Arg(1)

	config := raft.DefaultConfig()
	config.LocalID = raft.ServerID(flag.Arg(0))
	config.LogLevel = hclog.Debug.String()

	var configuration raft.Configuration
	configuration.Servers = []raft.Server{{
		ID:      raft.ServerID(flag.Arg(0)),
		Address: raft.ServerAddress(myAddr),
		Suffrage: raft.Voter,
	}}

	// transport
	listener, err := net.Listen("tcp4", myAddr)
	if err != nil {
		panic(err)
	}

	mux := cmux.New(listener)

	raftListener := mux.Match(func(r io.Reader) bool {
		b := make([]byte, 1)
		if _, err := r.Read(b); err != nil {
			return false
		}
		return bytes.Compare(b, []byte{byte(RaftRPC)}) == 0
	})

	transport := raft.NewNetworkTransport(NewStreamLayer(raftListener), 5, 10 * time.Second, os.Stderr)
	// END transport

	// fsm

	pool, err := pgxpool.New(context.TODO(), os.Getenv("PG_CONN"))
	if err != nil {
		panic(err)
	}

	defer pool.Close()

	messagesRepo := postgres.NewMessagesRepository(pool, "search.messages")
	filesRepo := postgres.NewFilesRepository(pool, "search.files")
	threadsRepo := postgres.NewThreadsRepository(pool, "search.threads")
	translationsRepo := postgres.NewTranslationsRepository(pool, "search.translations")
	dumper := postgres.NewDumper(pool, "search.messages", "search.files", "search.threads", "search.translations")

	fsm := machine.New(messagesRepo, filesRepo, threadsRepo, translationsRepo, dumper)

	// END fsm

	// migrate

	goose.SetVerbose(true)
	goose.SetTableName("search_goose_db_version")

	db, err := sql.Open("pgx", os.Getenv("PG_CONN"))
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "failed to close db", err)
		}
	}()

	goose.SetBaseFS(migrations.FS)

	if err := goose.SetDialect("postgres"); err != nil {
		panic(err)
	}

	if err := goose.Up(db, "."); err != nil {
		panic(err)
	}

	// END migrate

	// store

	logStore, err := raftboltdb.NewBoltStore(filepath.Join("./data.search/raft", "log"))
	if err != nil {
		panic(err)
	}
	stableStore, err := raftboltdb.NewBoltStore(filepath.Join("./data.search/raft", "stable"))
	if err != nil {
		panic(err)
	}

	snapshotStore, err := raft.NewFileSnapshotStore(filepath.Join("./data.search/raft", "snapshot"), 1, os.Stderr)
	if err != nil {
		panic(err)
	}

	// END store

	// RecoverCluster can exit without calling the snapshot's Release method.
	defer func() {
		if err := dumper.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "failed to close search dumper", err)
		}
	}()

	err = raft.RecoverCluster(config, fsm, logStore, stableStore, snapshotStore, transport, configuration)
	if err != nil {
		panic(err)
	}

	if err := goose.Reset(db, "."); err != nil {
		fmt.Fprintln(os.Stderr, "failed to reset db", err)
	}
}
