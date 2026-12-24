package postgres

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/db/messages/internal/machine"
)

// Each query owns its rows. The three producers can run in any order.
type dumpRows struct {
	pgx.Rows
	values    []any
	remaining int
	queryErr  error
	scanErr   error
	rowsErr   error
	closed    bool
}

func (r *dumpRows) Next() bool {
	r.remaining--
	return r.remaining >= 0
}

func (r *dumpRows) Scan(dest ...any) error {
	if r.scanErr != nil {
		return r.scanErr
	}
	if len(dest) != len(r.values) {
		return fmt.Errorf("got %d columns for %d values", len(dest), len(r.values))
	}
	for i, value := range r.values {
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}

func (r *dumpRows) Err() error { return r.rowsErr }
func (r *dumpRows) Close()     { r.closed = true }

type dumpDB struct {
	rows map[string]*dumpRows
	tx   *restoreTx
}

func (db *dumpDB) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	_, table, _ := strings.Cut(sql, " FROM ")
	if rows := db.rows[table]; rows != nil {
		if rows.queryErr != nil {
			return nil, rows.queryErr
		}
		return rows, nil
	}
	return nil, fmt.Errorf("unexpected query %q", sql)
}

func (db *dumpDB) Begin(context.Context) (pgx.Tx, error) { return db.tx, nil }

type statement struct {
	sql  string
	args []any
}

type restoreTx struct {
	pgx.Tx
	statements []statement
	failAt     int
	execErr    error
	commitErr  error
	finished   string
}

func (tx *restoreTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	tx.statements = append(tx.statements, statement{sql, args})
	if len(tx.statements) == tx.failAt {
		return pgconn.CommandTag{}, tx.execErr
	}
	return pgconn.CommandTag{}, nil
}

func (tx *restoreTx) Commit(context.Context) error {
	tx.finished = "commit"
	return tx.commitErr
}

func (tx *restoreTx) Rollback(context.Context) error {
	// pgx.BeginFunc defers a rollback even after a successful commit.
	if tx.finished != "" {
		return pgx.ErrTxClosed
	}
	tx.finished = "rollback"
	return nil
}

func snapshotDB(count int) *dumpDB {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := created.Add(time.Hour)
	return &dumpDB{
		rows: map[string]*dumpRows{
			"messages": {remaining: count, values: []any{
				int64(7), "note", true, "note-7", int64(3), "title", &created, &updated, false,
				int64(4), int64(2048), true,
			}},
			"translations": {remaining: count, values: []any{
				int64(7), "fr", "texte", "titre", &created, &updated, true,
			}},
			"comments": {remaining: count, values: []any{
				int64(9), int64(7), int64(3), "comment", []byte{0, 255}, created, updated,
			}},
		},
		tx: &restoreTx{},
	}
}

func TestDumperReadAndRestore(t *testing.T) {
	db := snapshotDB(1)
	d := NewDumper(db, "messages", "translations", "comments")
	d.Open(t.Context())
	var records []*messages.MessagesSnapshot
	for {
		record, err := d.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, record)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}

	err := d.WithRestoreTx(t.Context(), func(ctx context.Context) error {
		for _, record := range records {
			if err := d.Restore(ctx, record); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	calls := db.tx.statements
	if db.tx.finished != "commit" || len(calls) != 4 {
		t.Fatalf("got %d statements and %q, want truncate, three inserts and commit", len(calls), db.tx.finished)
	}
	if calls[0].sql != "TRUNCATE TABLE messages, translations, comments" {
		t.Fatalf("unexpected first statement: %s", calls[0].sql)
	}
	const created, updated = "2026-01-02T03:04:05Z", "2026-01-02T04:04:05Z"
	want := map[string][]any{
		"messages":     {int64(7), "note", true, "note-7", int64(3), "title", created, updated, false, int64(4), int64(2048), true},
		"translations": {int64(7), "fr", "texte", "titre", created, updated, true},
		"comments":     {int64(9), int64(7), int64(3), "comment", []byte{0, 255}, created, updated},
	}
	for _, call := range calls[1:] {
		table, _, _ := strings.Cut(strings.TrimPrefix(call.sql, "INSERT INTO "), "(")
		if !reflect.DeepEqual(call.args, want[table]) {
			t.Errorf("%s: got %v, want %v", call.sql, call.args, want[table])
		}
		delete(want, table)
	}
	if len(want) != 0 {
		t.Errorf("missing inserts: %v", want)
	}
}

func TestDumperReadReturnsDatabaseError(t *testing.T) {
	for _, table := range []string{"messages", "translations", "comments"} {
		for _, stage := range []string{"query", "scan", "iteration"} {
			t.Run(table+"/"+stage, func(t *testing.T) {
				db := snapshotDB(0)
				rows := db.rows[table]
				failure := errors.New("database failure")
				switch stage {
				case "query":
					rows.queryErr = failure
				case "scan":
					rows.remaining = 1
					rows.scanErr = failure
				case "iteration":
					rows.rowsErr = failure
				}
				d := NewDumper(db, "messages", "translations", "comments")
				d.Open(t.Context())
				defer d.Close()
				if record, err := d.Read(); record != nil || !errors.Is(err, failure) {
					t.Fatalf("Read returned (%v, %v), want (nil, %v)", record, err, failure)
				}
			})
		}
	}
}

func TestDumperRestoreRejectsInvalidCalls(t *testing.T) {
	db := snapshotDB(0)
	d := NewDumper(db, "messages", "translations", "comments")
	record := &messages.MessagesSnapshot{Item: &messages.MessagesSnapshot_Message{
		Message: &messages.MessageSnapshotItem{Id: 7},
	}}
	if err := d.Restore(t.Context(), record); err == nil {
		t.Fatal("Restore accepted a record outside a transaction")
	}
	err := d.WithRestoreTx(t.Context(), func(ctx context.Context) error {
		return d.Restore(ctx, &messages.MessagesSnapshot{})
	})
	if err == nil || db.tx.finished != "rollback" {
		t.Fatalf("missing item returned %v and transaction ended with %q", err, db.tx.finished)
	}
}

func TestDumperCancelsBlockedSends(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := snapshotDB(1000)
		d := NewDumper(db, "messages", "translations", "comments")
		ctx, cancel := context.WithCancel(t.Context())
		d.Open(ctx)
		defer d.Close()

		// Wait for all three producers to block on the full channel.
		synctest.Wait()
		if len(d.ch) != cap(d.ch) {
			t.Fatal("expected a full channel")
		}
		cancel()
		synctest.Wait()
		for name, rows := range db.rows {
			if !rows.closed {
				t.Errorf("%s producer is still blocked after cancellation", name)
			}
		}
	})
}

func TestDumperCloseBeforeReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := snapshotDB(1000)
		d := NewDumper(db, "messages", "translations", "comments")
		d.Open(t.Context())
		synctest.Wait()
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
		if d.ctx.Err() != context.Canceled || len(d.ch) != 0 {
			t.Fatalf("Close left context error %v and %d queued records", d.ctx.Err(), len(d.ch))
		}
		for name, rows := range db.rows {
			if !rows.closed {
				t.Errorf("Close returned before the %s query finished", name)
			}
		}
	})
}

func TestRestoreTransaction(t *testing.T) {
	// A length-prefixed message followed by a truncated or complete second record.
	first := append(binary.BigEndian.AppendUint64(nil, 4), 0x0a, 0x02, 0x08, 0x01)
	second := append(binary.BigEndian.AppendUint64(nil, 4), 0x0a, 0x02, 0x08, 0x02)
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name       string
		data       []byte
		tx         restoreTx
		wantErr    error
		statements int
		finished   string
	}{
		{"empty snapshot", nil, restoreTx{}, nil, 1, "commit"},
		{"truncate failure", first, restoreTx{failAt: 1, execErr: dbErr}, dbErr, 1, "rollback"},
		{"truncated second record", append(first, second[:9]...), restoreTx{}, io.ErrUnexpectedEOF, 2, "rollback"},
		{"second insert failure", append(first, second...), restoreTx{failAt: 3, execErr: dbErr}, dbErr, 3, "rollback"},
		{"commit failure", first, restoreTx{commitErr: dbErr}, dbErr, 2, "commit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := NewDumper(&dumpDB{tx: &tc.tx}, "messages", "translations", "comments")
			err := machine.New(nil, nil, nil, d).Restore(io.NopCloser(bytes.NewReader(tc.data)))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Restore returned %v, want %v", err, tc.wantErr)
			}
			if len(tc.tx.statements) != tc.statements || tc.tx.finished != tc.finished {
				t.Fatalf("got %d statements and %q, want %d and %q", len(tc.tx.statements), tc.tx.finished, tc.statements, tc.finished)
			}
		})
	}
}
