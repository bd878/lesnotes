package machine

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"

	"github.com/hashicorp/raft"
	"google.golang.org/protobuf/proto"

	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/internal/store"
)

type snapshot struct {
	store  *store.Store
	dumper Dumper
}

func (f *Machine) Snapshot() (raft.FSMSnapshot, error) {
	slog.Debug("snapshotting messages")

	s := &snapshot{}

	file, err := os.CreateTemp("", "messages_*.bin")
	if err != nil {
		return nil, err
	}

	s.store, err = store.NewStore(file)
	if err != nil {
		return nil, err
	}

	s.dumper = f.dumper
	s.dumper.Open(context.Background())

	return s, nil
}

func (f *Machine) Restore(reader io.ReadCloser) error {
	slog.Debug("restoring fsm from snapshot")

	s := store.NewReader(reader)
	defer s.Close()

	return f.dumper.WithRestoreTx(context.Background(), func(ctx context.Context) error {
		return f.restoreRecords(ctx, s)
	})
}

func (f *Machine) restoreRecords(ctx context.Context, s *store.Reader) error {
	for record := 1; ; record++ {
		size, err := s.ReadSize()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read message snapshot record %d size: %w", record, err)
		}
		if size == 0 || size > math.MaxInt32 {
			return fmt.Errorf("invalid message snapshot record %d size: %d", record, size)
		}

		// Grow with the bytes received instead of allocating an unchecked length.
		data, err := io.ReadAll(io.LimitReader(s, int64(size)))
		if err != nil {
			return fmt.Errorf("read message snapshot record %d: %w", record, err)
		}
		if uint64(len(data)) != size {
			return fmt.Errorf("read message snapshot record %d (%d of %d bytes): %w", record, len(data), size, io.ErrUnexpectedEOF)
		}

		var snapshot messages.MessagesSnapshot
		if err := proto.Unmarshal(data, &snapshot); err != nil {
			return fmt.Errorf("decode message snapshot record %d: %w", record, err)
		}
		if snapshot.Item == nil {
			return fmt.Errorf("message snapshot record %d has no recognized item", record)
		}
		if err := f.dumper.Restore(ctx, &snapshot); err != nil {
			return fmt.Errorf("restore message snapshot record %d: %w", record, err)
		}
	}
}

func (s *snapshot) Persist(sink raft.SnapshotSink) error {
	slog.Debug("persisting snapshot")

	for {
		snapshot, err := s.dumper.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if snapshot.Item == nil {
			return fmt.Errorf("cannot persist message snapshot without an item")
		}

		data, err := proto.Marshal(snapshot)
		if err != nil {
			return err
		}

		if len(data) > math.MaxInt32 {
			return fmt.Errorf("invalid message snapshot record size: %d", len(data))
		}
		if _, err := s.store.Append(data); err != nil {
			return err
		}
	}

	if err := s.store.Seek(); err != nil {
		return err
	}

	n, err := io.Copy(sink, s.store.File)
	if err != nil {
		return err
	}

	slog.Debug("store persisted", slog.Int64("n", n))

	return nil
}

func (s *snapshot) Release() {
	slog.Debug("release snapshot")
	if err := s.store.Close(); err != nil {
		slog.Error("cannot close store file", slog.String("error", err.Error()))
	}

	if err := s.dumper.Close(); err != nil {
		slog.Error("cannot close message dumper", slog.String("error", err.Error()))
	}
}
