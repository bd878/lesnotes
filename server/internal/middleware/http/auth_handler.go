package middleware

import (
	"context"
	"errors"
	"net/http"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sessions "github.com/bd878/gallery/server/db/sessions/pkg/model"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

var (
	ErrNoSession  = errors.New("no session")
	ErrNoPublicID = errors.New("no public user id")
)

type UserContextKey struct{}

type UsersGateway interface {
	GetUser(ctx context.Context, userID int64) (*users.User, error)
}

type SessionsGateway interface {
	GetSession(ctx context.Context, token string) (*sessions.Session, error)
}

type authBuilder struct {
	users        UsersGateway
	sessions     SessionsGateway
	publicUserID int64
	next         Handler
}

func AuthBuilder(users UsersGateway, sessions SessionsGateway, publicUserID int64) MiddlewareFunc {
	return func(next Handler) Handler {
		return &authBuilder{users: users, sessions: sessions, publicUserID: publicUserID, next: next}
	}
}

func (b *authBuilder) Handle(w http.ResponseWriter, req *http.Request) error {
	cookie, err := req.Cookie("token")
	switch err {
	case http.ErrNoCookie:
		return b.withPublicFallback(w, req, "")
	case nil:
		return b.withPublicFallback(w, req, cookie.Value)
	default:
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongToken,
			Explain: "bad cookie",
		})

		return err
	}
}

func (b *authBuilder) withPublicFallback(w http.ResponseWriter, req *http.Request, token string) error {
	user, err := b.restoreAuthorizedUser(req.Context(), token)
	if err == ErrNoSession {
		if b.publicUserID == 0 {
			err = ErrNoPublicID
		} else {
			user, err = b.users.GetUser(req.Context(), b.publicUserID)
		}
	}

	return b.withUser(w, req, user, err)
}

func (b *authBuilder) restoreAuthorizedUser(ctx context.Context, token string) (*users.User, error) {
	if token == "" {
		return nil, ErrNoSession
	}

	session, err := b.sessions.GetSession(ctx, token)
	if status.Code(err) == codes.NotFound {
		return nil, ErrNoSession
	}

	if err != nil {
		return nil, err
	}

	expiresAt, err := time.Parse(time.RFC3339, session.ExpiresAt)
	if err != nil {
		return nil, err
	}

	if !expiresAt.After(time.Now()) {
		return nil, ErrNoSession
	}

	user, err := b.users.GetUser(ctx, session.UserID)
	if status.Code(err) == codes.NotFound {
		return nil, ErrNoSession
	}

	return user, err
}

func (b *authBuilder) withUser(w http.ResponseWriter, req *http.Request, user *users.User, err error) error {
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeReadFailed,
			Explain: "failed to load user",
		})

		return err
	}

	req = req.WithContext(context.WithValue(req.Context(), UserContextKey{}, user))

	return b.next.Handle(w, req)
}
