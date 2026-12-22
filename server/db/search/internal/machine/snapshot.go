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

	"github.com/bd878/gallery/server/api/search"
	"github.com/bd878/gallery/server/internal/store"
)

type snapshot struct {
	dumper Dumper
}

func (f *Machine) Snapshot() (raft.FSMSnapshot, error) {
	slog.Debug("snapshotting search")

	// Establish the database snapshot before Raft resumes applying commands.
	if err := f.dumper.Open(context.Background()); err != nil {
		return nil, err
	}

	return &snapshot{dumper: f.dumper}, nil
}

func (f *Machine) Restore(reader io.ReadCloser) error {
	slog.Debug("restoring search from snapshot")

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
			return fmt.Errorf("read search snapshot record %d size: %w", record, err)
		}

		if size == 0 || size > math.MaxInt32 {
			return fmt.Errorf("invalid search snapshot record %d size: %d", record, size)
		}

		// Grow with the bytes received instead of trusting the declared size.
		data, err := io.ReadAll(io.LimitReader(s, int64(size)))
		if err != nil {
			return fmt.Errorf("read search snapshot record %d: %w", record, err)
		}

		if uint64(len(data)) != size {
			return fmt.Errorf("read search snapshot record %d (%d of %d bytes): %w", record, len(data), size, io.ErrUnexpectedEOF)
		}

		var item search.SearchSnapshot
		if err := proto.Unmarshal(data, &item); err != nil {
			return fmt.Errorf("decode search snapshot record %d: %w", record, err)
		}

		if item.GetItem() == nil {
			return fmt.Errorf("search snapshot record %d has no recognized item", record)
		}

		if err := f.dumper.Restore(ctx, &item); err != nil {
			return fmt.Errorf("restore search snapshot record %d: %w", record, err)
		}
	}
}

func (s *snapshot) Persist(sink raft.SnapshotSink) error {
	slog.Debug("persisting search snapshot")

	// Finish reading all four tables before writing any records to Raft.
	file, err := os.CreateTemp("", "search_*.bin")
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

		if item.GetItem() == nil {
			return fmt.Errorf("cannot persist search snapshot without an item")
		}

		data, err := proto.Marshal(item)
		if err != nil {
			return err
		}

		if len(data) > math.MaxInt32 {
			return fmt.Errorf("invalid search snapshot record size: %d", len(data))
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
		return fmt.Errorf("write search snapshot: %w", err)
	}

	slog.Debug("search snapshot persisted", slog.Int64("bytes", n))

	return nil
}

func (s *snapshot) Release() {
	slog.Debug("release search snapshot")

	if err := s.dumper.Close(); err != nil {
		slog.Error("cannot close search dumper", slog.String("error", err.Error()))
	}
}
