package machine

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
	"testing/iotest"

	"google.golang.org/protobuf/proto"

	"github.com/bd878/gallery/server/api/comments"
	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/api/translations"
)

type memoryDumper struct {
	source  []*messages.MessagesSnapshot
	readErr error
	opened  bool
	closed  bool

	transactions int
	restored     []*messages.MessagesSnapshot
	writeErr     error
}

func (d *memoryDumper) Open(context.Context) { d.opened = true }

func (d *memoryDumper) Read() (*messages.MessagesSnapshot, error) {
	if len(d.source) == 0 {
		if d.readErr != nil {
			return nil, d.readErr
		}
		return nil, io.EOF
	}
	record := d.source[0]
	d.source = d.source[1:]
	return record, nil
}

func (d *memoryDumper) Close() error {
	d.closed = true
	return nil
}

func (d *memoryDumper) WithRestoreTx(ctx context.Context, restore func(context.Context) error) error {
	d.transactions++
	return restore(ctx)
}

func (d *memoryDumper) Restore(_ context.Context, record *messages.MessagesSnapshot) error {
	d.restored = append(d.restored, record)
	return d.writeErr
}

type snapshotSink struct{ io.Writer }

func (snapshotSink) ID() string    { return "test" }
func (snapshotSink) Close() error  { return nil }
func (snapshotSink) Cancel() error { return nil }

func persistSnapshot(t *testing.T, d *memoryDumper, dst io.Writer) error {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	s, err := New(nil, nil, nil, d).Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Release()
	if !d.opened {
		t.Fatal("Snapshot did not open the dumper")
	}
	return s.Persist(snapshotSink{dst})
}

func TestSnapshotRoundTrip(t *testing.T) {
	want := []*messages.MessagesSnapshot{
		{Item: &messages.MessagesSnapshot_Message{Message: &messages.MessageSnapshotItem{
			Id: 7, UserId: 3, Text: "Une note", Private: true,
		}}},
		{Item: &messages.MessagesSnapshot_Translation{Translation: &translations.TranslationSnapshotItem{
			Id: 7, Lang: "en", Text: "A note", Deleted: true,
		}}},
		{Item: &messages.MessagesSnapshot_Comment{Comment: &comments.CommentSnapshotItem{
			Id: 9, MessageId: 7, Text: "Voilà", Metadata: []byte{0, 1, 255},
		}}},
	}
	d := &memoryDumper{source: want}
	var sink bytes.Buffer
	if err := persistSnapshot(t, d, &sink); err != nil {
		t.Fatal(err)
	}
	if !d.closed {
		t.Fatal("Release did not close the dumper")
	}

	// Fragment both headers and bodies, including EOF with the last byte.
	reader := iotest.DataErrReader(iotest.OneByteReader(&sink))
	if err := New(nil, nil, nil, d).Restore(io.NopCloser(reader)); err != nil {
		t.Fatal(err)
	}
	if d.transactions != 1 || len(d.restored) != len(want) {
		t.Fatalf("got %d transactions and %d records, want 1 and %d", d.transactions, len(d.restored), len(want))
	}
	for i, record := range want {
		if !proto.Equal(d.restored[i], record) {
			t.Errorf("record %d: got %v, want %v", i, d.restored[i], record)
		}
	}
}

func TestPersistRejectsIncompleteDump(t *testing.T) {
	queryErr := errors.New("query failed")
	valid := &messages.MessagesSnapshot{Item: &messages.MessagesSnapshot_Message{
		Message: &messages.MessageSnapshotItem{Id: 7},
	}}
	invalid := &messages.MessagesSnapshot{Item: &messages.MessagesSnapshot_Message{
		Message: &messages.MessageSnapshotItem{Id: 8, Text: "\xff"},
	}}
	for _, tc := range []struct {
		name    string
		source  []*messages.MessagesSnapshot
		readErr error
		wantErr error
	}{
		{"query failure", []*messages.MessagesSnapshot{valid}, queryErr, queryErr},
		{"missing item", []*messages.MessagesSnapshot{valid, {}}, nil, nil},
		{"invalid UTF-8", []*messages.MessagesSnapshot{valid, invalid}, nil, proto.Error},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &memoryDumper{source: tc.source, readErr: tc.readErr}
			var sink bytes.Buffer
			err := persistSnapshot(t, d, &sink)
			if err == nil || (tc.wantErr != nil && !errors.Is(err, tc.wantErr)) {
				t.Fatalf("unexpected Persist result: %v", err)
			}
			if sink.Len() != 0 || !d.closed {
				t.Fatalf("published %d bytes, dumper closed = %v", sink.Len(), d.closed)
			}
		})
	}
}

func TestPersistReturnsSinkError(t *testing.T) {
	d := &memoryDumper{source: []*messages.MessagesSnapshot{
		{Item: &messages.MessagesSnapshot_Message{Message: &messages.MessageSnapshotItem{Id: 7}}},
	}}
	reader, writer := io.Pipe()
	defer writer.Close()
	sinkErr := errors.New("sink failed")
	reader.CloseWithError(sinkErr)
	if err := persistSnapshot(t, d, writer); !errors.Is(err, sinkErr) {
		t.Fatalf("Persist returned %v, want %v", err, sinkErr)
	}
}

type snapshotReader struct {
	io.Reader
	closed bool
}

func (r *snapshotReader) Close() error {
	r.closed = true
	return nil
}

func TestRestoreRejectsInvalidRecords(t *testing.T) {
	header := func(size uint64) []byte { return binary.BigEndian.AppendUint64(nil, size) }
	record := func(size uint64, body ...byte) io.Reader {
		return bytes.NewReader(append(header(size), body...))
	}
	readErr := errors.New("read failed")
	for _, tc := range []struct {
		name    string
		reader  io.Reader
		wantErr error
		message string
	}{
		{"partial header", bytes.NewReader(header(5)[:7]), io.ErrUnexpectedEOF, ""},
		{"missing body", record(5), io.ErrUnexpectedEOF, ""},
		{"partial body", record(5, 0x0a, 0x00), io.ErrUnexpectedEOF, ""},
		{"empty record", record(0), nil, "invalid message snapshot record 1 size"},
		{"oversized record", record(math.MaxInt32 + 1), nil, "invalid message snapshot record 1 size"},
		{"invalid protobuf", record(1, 0xff), proto.Error, ""},
		{"unknown item", record(2, 0x12, 0x00), nil, "no recognized item"},
		{"header read error", iotest.ErrReader(readErr), readErr, ""},
		{"body read error", io.MultiReader(record(5), iotest.ErrReader(readErr)), readErr, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &snapshotReader{Reader: tc.reader}
			d := &memoryDumper{}
			err := New(nil, nil, nil, d).Restore(reader)
			if err == nil {
				t.Fatal("Restore accepted an invalid record")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("Restore returned %v, want %v", err, tc.wantErr)
			}
			if tc.message != "" && !strings.Contains(err.Error(), tc.message) {
				t.Errorf("Restore returned %v, want an error containing %q", err, tc.message)
			}
			if !reader.closed {
				t.Error("Restore left the reader open")
			}
			if len(d.restored) != 0 {
				t.Fatalf("attempted to insert %d invalid records", len(d.restored))
			}
		})
	}
}

func TestRestoreStopsOnInsertError(t *testing.T) {
	// Two valid message records. The first failed insert must stop the restore.
	record := append(binary.BigEndian.AppendUint64(nil, 2), 0x0a, 0x00)
	d := &memoryDumper{writeErr: errors.New("insert failed")}
	reader := io.NopCloser(bytes.NewReader(bytes.Repeat(record, 2)))
	err := New(nil, nil, nil, d).Restore(reader)
	if !errors.Is(err, d.writeErr) || len(d.restored) != 1 {
		t.Fatalf("got %d insert attempts and error %v, want one attempt and %v", len(d.restored), err, d.writeErr)
	}
}
