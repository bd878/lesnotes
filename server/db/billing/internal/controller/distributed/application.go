package application

import (
	"time"
	"context"
	"bytes"
	"log/slog"

	"google.golang.org/protobuf/encoding/prototext"

	"github.com/bd878/gallery/server/api"
	"github.com/bd878/gallery/server/api/billing"
	"github.com/bd878/gallery/server/db/billing/pkg/machine"
)

type PaymentsRepository interface {
	GetPayment(ctx context.Context, id, userID int64) (payment *billing.Payment, err error)
}

type InvoicesRepository interface {
	GetInvoice(ctx context.Context, id string, userID int64) (invoice *billing.Invoice, err error)
}

type Consensus interface {
	Apply(ctx context.Context, cmd []byte, timeout time.Duration) (err error)
	GetServers(ctx context.Context) ([]*api.Server, error)
}

type Distributed struct {
	consensus      Consensus
	paymentsRepo   PaymentsRepository
	invoicesRepo   InvoicesRepository
}

func New(consensus Consensus, paymentsRepo PaymentsRepository,
	invoicesRepo InvoicesRepository) *Distributed {
	return &Distributed{
		consensus:      consensus,
		paymentsRepo:   paymentsRepo,
		invoicesRepo:   invoicesRepo,
	}
}

func (m *Distributed) Apply(ctx context.Context, reqType machine.RequestType, cmd []byte, duration time.Duration) (err error) {
	var buf bytes.Buffer
	_, err = buf.Write([]byte{byte(reqType)})
	if err != nil {
		return
	}

	_, err = buf.Write(cmd)
	if err != nil {
		return
	}

	timedCtx, cancel := context.WithTimeout(ctx, 5 * time.Second)
	defer cancel()

	return m.consensus.Apply(timedCtx, buf.Bytes(), duration)
}

func (m *Distributed) GetInvoice(ctx context.Context, id string, userID int64) (invoice *billing.Invoice, err error) {
	slog.Debug("get invoice", slog.String("id", id), slog.Int64("user_id", userID))
	return m.invoicesRepo.GetInvoice(ctx, id, userID)
}

func (m *Distributed) GetPayment(ctx context.Context, id, userID int64) (payment *billing.Payment, err error) {
	slog.Debug("get payment", slog.Int64("id", id), slog.Int64("user_id", userID))
	return m.paymentsRepo.GetPayment(ctx, id, userID)
}

func (m *Distributed) GetServers(ctx context.Context) ([]*api.Server, error) {
	slog.Debug("get servers")
	servers, err := m.consensus.GetServers(ctx)
	if err != nil {
		return nil, err
	}
	out, err := prototext.Marshal(&api.Servers{Servers: servers})
	if err != nil {
		return nil, err
	}

	slog.Debug("servers", "data", string(out))
	return servers, nil
}