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

	"github.com/bd878/gallery/server/api/users"
	"github.com/bd878/gallery/server/internal/store"
	"github.com/bd878/gallery/server/users/pkg/model"
)

type snapshot struct {
	dumper UsersDumper
}

func (f *Machine) Snapshot() (raft.FSMSnapshot, error) {
	slog.Debug("snapshotting users")

	// Establish the database snapshot before Raft resumes applying commands.
	if err := f.usersDumper.Open(context.Background()); err != nil {
		return nil, err
	}

	return &snapshot{dumper: f.usersDumper}, nil
}

func (f *Machine) Restore(reader io.ReadCloser) error {
	slog.Debug("restoring users from snapshot")

	s := store.NewReader(reader)
	defer s.Close()

	return f.usersDumper.WithRestoreTx(context.Background(), func(ctx context.Context) error {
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
			return fmt.Errorf("read users snapshot record %d size: %w", record, err)
		}

		if size == 0 || size > math.MaxInt32 {
			return fmt.Errorf("invalid users snapshot record %d size: %d", record, size)
		}

		// Grow with the bytes received instead of trusting the declared size.
		data, err := io.ReadAll(io.LimitReader(s, int64(size)))
		if err != nil {
			return fmt.Errorf("read users snapshot record %d: %w", record, err)
		}

		if uint64(len(data)) != size {
			return fmt.Errorf("read users snapshot record %d (%d of %d bytes): %w", record, len(data), size, io.ErrUnexpectedEOF)
		}

		var item users.UsersSnapshot
		if err := proto.Unmarshal(data, &item); err != nil {
			return fmt.Errorf("decode users snapshot record %d: %w", record, err)
		}

		if item.GetItem() == nil {
			return fmt.Errorf("users snapshot record %d has no recognized item", record)
		}

		if err := f.usersDumper.Restore(ctx, &item); err != nil {
			return fmt.Errorf("restore users snapshot record %d: %w", record, err)
		}
	}
}

func (s *snapshot) Persist(sink raft.SnapshotSink) error {
	slog.Debug("persisting users snapshot")

	// Finish reading both tables before writing any records to Raft.
	file, err := os.CreateTemp("", "users_*.bin")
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
			return fmt.Errorf("cannot persist users snapshot without an item")
		}

		// The public account is created by the users migration.
		if user := item.GetUser(); user != nil && user.Id == model.PublicUserID {
			continue
		}

		data, err := proto.Marshal(item)
		if err != nil {
			return err
		}

		if len(data) > math.MaxInt32 {
			return fmt.Errorf("invalid users snapshot record size: %d", len(data))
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
		return fmt.Errorf("write users snapshot: %w", err)
	}

	slog.Debug("users snapshot persisted", slog.Int64("bytes", n))

	return nil
}

func (s *snapshot) Release() {
	slog.Debug("release users snapshot")

	if err := s.dumper.Close(); err != nil {
		slog.Error("cannot close users dumper", slog.String("error", err.Error()))
	}
}
