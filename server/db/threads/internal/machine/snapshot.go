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

	"github.com/bd878/gallery/server/api/threads"
	"github.com/bd878/gallery/server/internal/store"
)

type snapshot struct {
	dumper Dumper
}

func (f *Machine) Snapshot() (raft.FSMSnapshot, error) {
	slog.Debug("snapshotting threads")

	// Start the query before Raft resumes applying commands.
	if err := f.dumper.Open(context.Background()); err != nil {
		return nil, err
	}
	return &snapshot{dumper: f.dumper}, nil
}

func (f *Machine) Restore(reader io.ReadCloser) error {
	slog.Debug("restoring threads from snapshot")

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
			return fmt.Errorf("read thread snapshot record %d size: %w", record, err)
		}
		if size == 0 || size > math.MaxInt32 {
			return fmt.Errorf("invalid thread snapshot record %d size: %d", record, size)
		}

		// Grow with the bytes received instead of trusting the declared size.
		data, err := io.ReadAll(io.LimitReader(s, int64(size)))
		if err != nil {
			return fmt.Errorf("read thread snapshot record %d: %w", record, err)
		}
		if uint64(len(data)) != size {
			return fmt.Errorf("read thread snapshot record %d (%d of %d bytes): %w", record, len(data), size, io.ErrUnexpectedEOF)
		}

		var item threads.ThreadsSnapshot
		if err := proto.Unmarshal(data, &item); err != nil {
			return fmt.Errorf("decode thread snapshot record %d: %w", record, err)
		}
		if item.GetThread() == nil {
			return fmt.Errorf("thread snapshot record %d has no thread", record)
		}
		if err := f.dumper.Restore(ctx, &item); err != nil {
			return fmt.Errorf("restore thread snapshot record %d: %w", record, err)
		}
	}
}

func (s *snapshot) Persist(sink raft.SnapshotSink) error {
	slog.Debug("persisting thread snapshot")

	// Finish the whole query before writing any records to Raft.
	file, err := os.CreateTemp("", "threads_*.bin")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	staged, err := store.NewStore(file)
	if err != nil {
		return err
	}
	for {
		item, err := s.dumper.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if item.GetThread() == nil {
			return fmt.Errorf("cannot persist thread snapshot without a thread")
		}

		data, err := proto.Marshal(item)
		if err != nil {
			return err
		}
		if len(data) > math.MaxInt32 {
			return fmt.Errorf("invalid thread snapshot record size: %d", len(data))
		}
		if _, err := staged.Append(data); err != nil {
			return err
		}
	}

	if err := staged.Seek(); err != nil {
		return err
	}
	n, err := io.Copy(sink, file)
	if err != nil {
		return fmt.Errorf("write thread snapshot: %w", err)
	}
	slog.Debug("thread snapshot persisted", slog.Int64("bytes", n))
	return nil
}

func (s *snapshot) Release() {
	slog.Debug("release thread snapshot")
	if err := s.dumper.Close(); err != nil {
		slog.Error("cannot close thread dumper", slog.String("error", err.Error()))
	}
}
