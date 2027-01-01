package sessions

import (
	"github.com/bd878/gallery/server/api/sessions"
	"github.com/bd878/gallery/server/db/sessions/internal/controller/service"
	"github.com/bd878/gallery/server/db/sessions/internal/handler/grpc"
	"github.com/bd878/gallery/server/db/sessions/internal/repository/postgres"
	"github.com/bd878/gallery/server/internal/system"
)

func Root(svc system.Service) {
	sessionsRepo := postgres.NewSessionsRepository(svc.Pool(), "sessions.sessions")
	controller := service.New(sessionsRepo)
	handler := grpc.New(controller)

	sessions.RegisterSessionsServer(svc.RPC(), handler)
}
