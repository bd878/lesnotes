package machine

import (
	"log/slog"
	"context"

	"github.com/hashicorp/raft"
	"google.golang.org/protobuf/proto"
	"github.com/bd878/gallery/server/api/threads"
	"github.com/bd878/gallery/server/db/threads/pkg/machine"
)

type ThreadsRepository interface {
	AppendThread(ctx context.Context, id, userID, parentID int64, name, description, title string, private bool, createdAt, updatedAt string) (err error)
	UpdateThread(ctx context.Context, id, userID int64, name, description, title *string, updatedAt string) (err error)
	PrivateThread(ctx context.Context, id, userID int64, updatedAt string) error
	PublishThread(ctx context.Context, id, userID int64, updatedAt string) error
	DeleteThread(ctx context.Context, id, userID int64) error
	RestoreThread(ctx context.Context, id, userID int64) error
	ReorderThread(ctx context.Context, id, userID, parentID, nextID, prevID int64, updatedAt string) (err error)
	PrivateMessages(ctx context.Context, ids []int64, userID int64) error
	PublishMessages(ctx context.Context, ids []int64, userID int64) error
}

type Dumper interface {
	Open(ctx context.Context) error
	Read() (*threads.ThreadsSnapshot, error)
	Close() error

	WithRestoreTx(ctx context.Context, restore func(context.Context) error) error
	Restore(ctx context.Context, snapshot *threads.ThreadsSnapshot) error
}

var _ raft.FSM = (*Machine)(nil)

type Machine struct {
	threadsRepo       ThreadsRepository
	dumper            Dumper
}

func New(threadsRepo ThreadsRepository, dumper Dumper) *Machine {
	return &Machine{
		dumper:        dumper,
		threadsRepo:   threadsRepo,
	}
}

func (f *Machine) Apply(record *raft.Log) interface{} {
	buf := record.Data
	reqType := machine.RequestType(buf[0])
	switch reqType {
	case machine.AppendRequest:
		return f.applyAppend(buf[1:])
	case machine.UpdateRequest:
		return f.applyUpdate(buf[1:])
	case machine.DeleteRequest:
		return f.applyDelete(buf[1:])
	case machine.RestoreRequest:
		return f.applyRestore(buf[1:])
	case machine.PublishRequest:
		return f.applyPublish(buf[1:])
	case machine.PrivateRequest:
		return f.applyPrivate(buf[1:])
	case machine.ReorderRequest:
		return f.applyReorder(buf[1:])
	case machine.PublishMessagesRequest:
		return f.applyPublishMessages(buf[1:])
	case machine.PrivateMessagesRequest:
		return f.applyPrivateMessages(buf[1:])
	default:
		slog.Error("unknown request type", slog.Any("type", reqType))
	}
	return nil
}

func (f *Machine) applyAppend(raw []byte) interface{} {
	var cmd threads.AppendCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.AppendThread(context.TODO(), cmd.Id, cmd.UserId, cmd.ParentId, cmd.Name, cmd.Description, cmd.Title, cmd.Private, cmd.CreatedAt, cmd.UpdatedAt)
}

func (f *Machine) applyReorder(raw []byte) interface{} {
	var cmd threads.ReorderCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.ReorderThread(context.TODO(), cmd.Id, cmd.UserId, cmd.ParentId, cmd.NextId, cmd.PrevId, cmd.UpdatedAt)
}

func (f *Machine) applyUpdate(raw []byte) interface{} {
	var cmd threads.UpdateCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.UpdateThread(context.TODO(), cmd.Id, cmd.UserId, cmd.Name, cmd.Description, cmd.Title, cmd.UpdatedAt)
}

func (f *Machine) applyDelete(raw []byte) interface{} {
	var cmd threads.DeleteCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.DeleteThread(context.TODO(), cmd.Id, cmd.UserId)
}

func (f *Machine) applyRestore(raw []byte) interface{} {
	var cmd threads.RestoreCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.RestoreThread(context.TODO(), cmd.Id, cmd.UserId)
}

func (f *Machine) applyPublish(raw []byte) interface{} {
	var cmd threads.PublishCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.PublishThread(context.TODO(), cmd.Id, cmd.UserId, cmd.UpdatedAt)
}

func (f *Machine) applyPrivate(raw []byte) interface{} {
	var cmd threads.PrivateCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.PrivateThread(context.TODO(), cmd.Id, cmd.UserId, cmd.UpdatedAt)
}

func (f *Machine) applyPublishMessages(raw []byte) interface{} {
	var cmd threads.PublishMessagesCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.PublishMessages(context.TODO(), cmd.Ids, cmd.UserId)
}

func (f *Machine) applyPrivateMessages(raw []byte) interface{} {
	var cmd threads.PrivateMessagesCommand
	proto.Unmarshal(raw, &cmd)

	return f.threadsRepo.PrivateMessages(context.TODO(), cmd.Ids, cmd.UserId)
}
