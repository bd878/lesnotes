package service

import (
	"context"
	"time"

	"github.com/bd878/gallery/server/api/sessions"
	"github.com/bd878/gallery/server/internal/utils"
)

type SessionsRepository interface {
	Save(ctx context.Context, userID int64, token, createdAt, expiresAt string) error
	Get(ctx context.Context, token string) (*sessions.Session, error)
	List(ctx context.Context, userID int64) ([]*sessions.Session, error)
	Delete(ctx context.Context, token string) error
	DeleteAll(ctx context.Context, userID int64) error
}

type Controller struct {
	sessionsRepo SessionsRepository
}

func New(sessionsRepo SessionsRepository) *Controller {
	return &Controller{sessionsRepo: sessionsRepo}
}

func (c *Controller) CreateSession(ctx context.Context, userID int64) (*sessions.Session, error) {
	now := time.Now().UTC()
	session := &sessions.Session{
		UserId:    userID,
		Token:     utils.RandomString(10),
		CreatedAt: now.Format(time.RFC3339),
		ExpiresAt: now.Add(5 * 24 * time.Hour).Format(time.RFC3339),
	}

	err := c.sessionsRepo.Save(ctx, userID, session.Token, session.CreatedAt, session.ExpiresAt)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (c *Controller) GetSession(ctx context.Context, token string) (*sessions.Session, error) {
	return c.sessionsRepo.Get(ctx, token)
}

func (c *Controller) ListUserSessions(ctx context.Context, userID int64) ([]*sessions.Session, error) {
	return c.sessionsRepo.List(ctx, userID)
}

func (c *Controller) RemoveSession(ctx context.Context, token string) error {
	return c.sessionsRepo.Delete(ctx, token)
}

func (c *Controller) RemoveUserSessions(ctx context.Context, userID int64) error {
	return c.sessionsRepo.DeleteAll(ctx, userID)
}
