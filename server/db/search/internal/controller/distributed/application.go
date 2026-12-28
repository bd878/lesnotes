package application

import (
	"bytes"
	"context"
	"log/slog"
	"time"

	"google.golang.org/protobuf/encoding/prototext"

	"github.com/bd878/gallery/server/api"
	"github.com/bd878/gallery/server/api/search"
	"github.com/bd878/gallery/server/db/search/pkg/machine"
)

type MessagesRepository interface {
	SearchUserMessages(ctx context.Context, userID int64, substr string, public int) (list []*search.SearchMessage, err error)
	SearchSubtree(ctx context.Context, userID int64, substr string, parentID int64, name string, public int) (list []*search.SearchMessage, err error)
}

type FilesRepository interface {
}

type TranslationsRepository interface {
	SearchTranslations(ctx context.Context, userID int64, substr string) (list []*search.SearchTranslation, err error)
}

type Consensus interface {
	Apply(ctx context.Context, cmd []byte, timeout time.Duration) (err error)
	GetServers(ctx context.Context) ([]*api.Server, error)
}

type Distributed struct {
	consensus        Consensus
	messagesRepo     MessagesRepository
	filesRepo        FilesRepository
	translationsRepo TranslationsRepository
}

func New(consensus Consensus, messagesRepo MessagesRepository,
	filesRepo FilesRepository, translationsRepo TranslationsRepository) *Distributed {
	return &Distributed{
		consensus:        consensus,
		messagesRepo:     messagesRepo,
		filesRepo:        filesRepo,
		translationsRepo: translationsRepo,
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

	timedCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return m.consensus.Apply(timedCtx, buf.Bytes(), duration)
}

func (m *Distributed) SearchMessages(ctx context.Context, userID int64, substr string, parentID int64, name string, public int) (list []*search.SearchMessage, err error) {
	slog.Debug("search messages",
		slog.Int64("user_id", userID),
		slog.String("substr", substr),
		slog.Int64("parent_id", parentID),
		slog.Int("public", public),
		slog.String("name", name),
	)

	if parentID != 0 || name != "" {
		return m.messagesRepo.SearchSubtree(ctx, userID, substr, parentID, name, public)
	}

	return m.messagesRepo.SearchUserMessages(ctx, userID, substr, public)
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

// TODO: search files
// TODO: search translations
