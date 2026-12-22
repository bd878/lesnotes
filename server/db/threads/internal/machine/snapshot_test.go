package machine_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/protobuf/proto"

	"github.com/bd878/gallery/server/api/threads"
	"github.com/bd878/gallery/server/db/threads/internal/machine"
	"github.com/bd878/gallery/server/db/threads/internal/repository/postgres"
)

// Keep the real snapshot and dumper code on both sides of the round trip.
// Only the database rows and transaction are simulated.
type threadDB struct {
	pgx.Rows
	query    string
	values   [][]any
	queryErr error
	scanErr  error
	rowsErr  error
	closed   bool
	begins   int
	tx       threadTx
}

func (db *threadDB) Query(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
	db.query = query
	return db, db.queryErr
}

func (db *threadDB) Next() bool { return len(db.values) > 0 }
func (db *threadDB) Err() error { return db.rowsErr }
func (db *threadDB) Close()     { db.closed = true }

func (db *threadDB) Scan(dest ...any) error {
	if db.scanErr != nil {
		return db.scanErr
	}
	row := db.values[0]
	db.values = db.values[1:]
	if len(row) != len(dest) {
		return fmt.Errorf("scanning %d columns into %d destinations", len(row), len(dest))
	}
	for i, value := range row {
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}

func (db *threadDB) Begin(context.Context) (pgx.Tx, error) {
	db.begins++
	return &db.tx, nil
}

type threadTx struct {
	pgx.Tx
	queries   []string
	inserts   [][]any
	failAt    int
	execErr   error
	commitErr error
	finished  string
}

func (tx *threadTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	tx.queries = append(tx.queries, query)
	if len(tx.queries) == tx.failAt {
		return pgconn.CommandTag{}, tx.execErr
	}
	if strings.HasPrefix(query, "INSERT INTO ") {
		tx.inserts = append(tx.inserts, args)
	}
	return pgconn.CommandTag{}, nil
}

func (tx *threadTx) Commit(context.Context) error {
	tx.finished = "commit"
	return tx.commitErr
}

func (tx *threadTx) Rollback(context.Context) error {
	// pgx.BeginFunc also defers a rollback after the transaction has ended.
	if tx.finished != "" {
		return pgx.ErrTxClosed
	}
	tx.finished = "rollback"
	return nil
}

type sink struct{ io.Writer }

func (sink) ID() string    { return "threads" }
func (sink) Close() error  { return nil }
func (sink) Cancel() error { return nil }

func threadRow(id int64, deleted bool) []any {
	created := time.Date(2026, 1, 2, 3, 4, 5, 123456000, time.UTC)
	return []any{id, fmt.Sprintf("thread-%d", id), true, int64(11), int64(2), int64(9), int64(5),
		created, created.Add(time.Hour), "description", "titre", false, deleted}
}

func TestThreadSnapshotRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	db := &threadDB{values: [][]any{threadRow(7, true), threadRow(8, false)}}
	fsm := machine.New(nil, postgres.NewDumper(db, "threads.threads"))
	snapshot, err := fsm.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(db.query, "deleted") || len(db.values) != 2 {
		t.Fatalf("Snapshot must open the query before Persist reads any rows, got %q", db.query)
	}
	var data bytes.Buffer
	err = snapshot.Persist(sink{&data})
	snapshot.Release()
	if err != nil {
		t.Fatal(err)
	}
	if !db.closed {
		t.Fatal("Release left the query open")
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("temporary snapshot files: %v, error: %v", files, err)
	}

	// Split both length headers and bodies, returning EOF with the last byte.
	reader := iotest.DataErrReader(iotest.OneByteReader(&data))
	if err := fsm.Restore(io.NopCloser(reader)); err != nil {
		t.Fatal(err)
	}
	tx := &db.tx
	if db.begins != 1 || tx.finished != "commit" || len(tx.inserts) != 2 {
		t.Fatalf("got %d transactions, %d inserts and %q", db.begins, len(tx.inserts), tx.finished)
	}
	if tx.queries[0] != "TRUNCATE TABLE threads.threads" || !strings.Contains(tx.queries[1], "deleted") {
		t.Fatalf("unexpected restore statements: %v", tx.queries)
	}
	for i, want := range [][]any{threadRow(7, true), threadRow(8, false)} {
		want[7] = "2026-01-02T03:04:05.123456Z"
		want[8] = "2026-01-02T04:04:05.123456Z"
		if !reflect.DeepEqual(tx.inserts[i], want) {
			t.Errorf("thread %d: got %v, want %v", i, tx.inserts[i], want)
		}
	}
}

func TestThreadSnapshotReadErrors(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	failure := errors.New("database failure")
	for _, tc := range []struct {
		name string
		db   *threadDB
	}{
		{"query", &threadDB{queryErr: failure}},
		{"scan", &threadDB{values: [][]any{threadRow(7, false)}, scanErr: failure}},
		{"iteration after one row", &threadDB{values: [][]any{threadRow(7, true)}, rowsErr: failure}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fsm := machine.New(nil, postgres.NewDumper(tc.db, "threads.threads"))
			snapshot, err := fsm.Snapshot()
			if tc.db.queryErr != nil {
				if !errors.Is(err, failure) || snapshot != nil {
					t.Fatalf("Snapshot returned (%v, %v), want (nil, %v)", snapshot, err, failure)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var data bytes.Buffer
			err = snapshot.Persist(sink{&data})
			snapshot.Release()
			if !errors.Is(err, failure) || data.Len() != 0 || !tc.db.closed {
				t.Fatalf("Persist returned %v, published %d bytes, closed = %v", err, data.Len(), tc.db.closed)
			}
		})
	}
}

func TestThreadSnapshotReleaseWithoutPersist(t *testing.T) {
	db := &threadDB{values: [][]any{threadRow(7, true)}}
	snapshot, err := machine.New(nil, postgres.NewDumper(db, "threads.threads")).Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	snapshot.Release()
	if !db.closed || len(db.values) != 1 {
		t.Fatal("Release should close the open query without consuming the thread")
	}
}

func TestThreadSnapshotSinkFailure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	db := &threadDB{values: [][]any{threadRow(7, false)}}
	snapshot, err := machine.New(nil, postgres.NewDumper(db, "threads.threads")).Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Release()
	reader, writer := io.Pipe()
	defer writer.Close()
	sinkErr := errors.New("sink failed")
	reader.CloseWithError(sinkErr)
	if err := snapshot.Persist(sink{writer}); !errors.Is(err, sinkErr) {
		t.Fatalf("Persist returned %v, want %v", err, sinkErr)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("temporary snapshot files: %v, error: %v", files, err)
	}
}

func legacyThreadRecord(t *testing.T) []byte {
	t.Helper()
	// Older snapshots have no deleted field and use whole-second timestamps.
	data, err := proto.Marshal(&threads.ThreadsSnapshot{Item: &threads.ThreadsSnapshot_Thread{
		Thread: &threads.ThreadSnapshotItem{
			Id: 7, Name: "old", UserId: 11, PrivateMessage: true,
			CreatedAt: "2026-01-02T03:04:05Z", UpdatedAt: "2026-01-02T04:04:05Z",
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return append(binary.BigEndian.AppendUint64(nil, uint64(len(data))), data...)
}

func TestThreadRestoreRejectsInvalidRecords(t *testing.T) {
	first := legacyThreadRecord(t)
	header := func(n uint64) []byte { return binary.BigEndian.AppendUint64(nil, n) }
	readErr := errors.New("read failed")
	for _, tc := range []struct {
		name string
		tail io.Reader
		want error
	}{
		{"partial header", bytes.NewReader(header(5)[:7]), io.ErrUnexpectedEOF},
		{"missing body", bytes.NewReader(header(5)), io.ErrUnexpectedEOF},
		{"partial body", bytes.NewReader(append(header(5), 0x0a, 0x00)), io.ErrUnexpectedEOF},
		{"zero length", bytes.NewReader(header(0)), nil},
		{"oversized", bytes.NewReader(header(math.MaxInt32 + 1)), nil},
		{"invalid protobuf", bytes.NewReader(append(header(1), 0xff)), proto.Error},
		{"missing thread", bytes.NewReader(append(header(2), 0x12, 0x00)), nil},
		{"header read failure", iotest.ErrReader(readErr), readErr},
		{"body read failure", io.MultiReader(bytes.NewReader(header(5)), iotest.ErrReader(readErr)), readErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := &threadDB{}
			fsm := machine.New(nil, postgres.NewDumper(db, "threads.threads"))
			reader := io.MultiReader(bytes.NewReader(first), tc.tail)
			err := fsm.Restore(io.NopCloser(reader))
			if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) || !strings.Contains(err.Error(), "record 2") {
				t.Fatalf("unexpected result for invalid second record: %v", err)
			}
			if db.begins != 1 || db.tx.finished != "rollback" || len(db.tx.inserts) != 1 {
				t.Fatalf("expected rollback after one insert, got %q and %d inserts", db.tx.finished, len(db.tx.inserts))
			}
		})
	}
}

func TestThreadRestoreTransaction(t *testing.T) {
	first := legacyThreadRecord(t)
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name     string
		data     []byte
		tx       threadTx
		wantErr  error
		calls    int
		finished string
	}{
		{"empty snapshot", nil, threadTx{}, nil, 1, "commit"},
		{"legacy snapshot", first, threadTx{}, nil, 2, "commit"},
		{"truncate failure", first, threadTx{failAt: 1, execErr: dbErr}, dbErr, 1, "rollback"},
		{"insert failure", bytes.Repeat(first, 2), threadTx{failAt: 2, execErr: dbErr}, dbErr, 2, "rollback"},
		{"commit failure", first, threadTx{commitErr: dbErr}, dbErr, 2, "commit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := &threadDB{tx: tc.tx}
			fsm := machine.New(nil, postgres.NewDumper(db, "threads.threads"))
			err := fsm.Restore(io.NopCloser(bytes.NewReader(tc.data)))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Restore returned %v, want %v", err, tc.wantErr)
			}
			if len(db.tx.queries) != tc.calls || db.tx.finished != tc.finished {
				t.Fatalf("got %d statements and %q, want %d and %q", len(db.tx.queries), db.tx.finished, tc.calls, tc.finished)
			}
			if tc.wantErr == nil && len(tc.data) != 0 {
				row := db.tx.inserts[0]
				if row[0] != int64(7) || row[11] != true || row[12] != false {
					t.Errorf("incorrectly restored legacy row: %v", row)
				}
			}
		})
	}
}
