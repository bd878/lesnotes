package stream

import (
	"context"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"google.golang.org/protobuf/proto"

	"github.com/bd878/gallery/server/api"
	"github.com/bd878/gallery/server/internal/am"
	"github.com/bd878/gallery/server/internal/tm"
)

type outboxPublisher struct {
	js nats.JetStreamContext
}

// The processor marks rows published when Publish returns, so wait for the broker's acknowledgement.
func (p outboxPublisher) Publish(ctx context.Context, subject string, msg am.RawMessage) error {
	data, err := proto.Marshal(&api.StreamMessage{
		Id:   msg.ID(),
		Name: msg.MessageName(),
		Data: msg.Data(),
	})
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err = p.js.Publish(subject, data, nats.MsgId(msg.ID()), nats.Context(ctx))
	return err
}

func RunOutbox(ctx context.Context, js nats.JetStreamContext, store tm.OutboxStore) error {
	processor := tm.NewOutboxProcessor(outboxPublisher{js}, store)
	for {
		err := processor.Start(ctx)
		if ctx.Err() != nil || err == nil {
			return nil
		}

		slog.Error("files outbox failed, retrying", "error", err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Second):
		}
	}
}
