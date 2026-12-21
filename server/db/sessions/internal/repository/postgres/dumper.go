package postgres

import (
	"fmt"
	"time"
	"sync"
	"errors"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bd878/gallery/server/api/sessions"
	"log/slog"
)

type Dumper struct {
	pool              *pgxpool.Pool
	sessionsTableName string
	ctx               context.Context
	cancel            context.CancelCauseFunc
	ch                chan *sessions.SessionsSnapshot
	wg                sync.WaitGroup
}

func NewDumper(pool *pgxpool.Pool, sessionsTableName string) *Dumper {
	return &Dumper{
		pool:                 pool,
		sessionsTableName:    sessionsTableName,
	}
}

func (r *Dumper) Open(ctx context.Context) (ch chan *sessions.SessionsSnapshot, err error) {
	r.ctx, r.cancel = context.WithCancelCause(ctx)
	ch = make(chan *sessions.SessionsSnapshot, 100)
	r.ch = ch

	r.wg.Add(1)
	go r.runSessions()

	go func() {
		r.wg.Wait()
		close(r.ch)
	}()

	return
}

func (r *Dumper) runSessions() {
	query := "SELECT user_id, value, created_at, expires_at FROM %s"

	defer r.wg.Done()
	defer slog.Debug("sessions dump finished")

	rows, err := r.pool.Query(r.ctx, r.sessionsTable(query))
	if err != nil {
		slog.Error("sessions dump error", slog.String("error", err.Error()))
		r.cancel(err)
		return
	}

	defer rows.Close()

	for rows.Next() {
		session := &sessions.SessionSnapshotItem{}

		var createdAt, expiresAt *time.Time
		err = rows.Scan(&session.UserId, &session.Token, &createdAt, &expiresAt)
		if err != nil {
			slog.Error("sessions scan error", slog.String("error", err.Error()))
			r.cancel(err)
			return
		}

		session.CreatedAt = createdAt.Format(time.RFC3339)
		session.ExpiresAt = expiresAt.Format(time.RFC3339)

		select {
		case <-r.ctx.Done():
			return
		default:
		}

		r.ch <- &sessions.SessionsSnapshot{
			Item: &sessions.SessionsSnapshot_Session{
				Session: session,
			},
		}
	}

	if err := rows.Err(); err != nil {
		slog.Error("sessions rows error", slog.String("error", err.Error()))
		r.cancel(err)
		return
	}
}

func (r *Dumper) Close() (err error) {
	slog.Debug("close dumper")
	r.cancel(nil)
	r.wg.Wait()
	return nil
}

func (r *Dumper) Restore(ctx context.Context, snapshot *sessions.SessionsSnapshot) (err error) {
	switch v := snapshot.Item.(type) {
	case *sessions.SessionsSnapshot_Session:

		query := "INSERT INTO %s(user_id, value, created_at, expires_at) VALUES ($1, $2, $3, $4)"

		_, err = r.pool.Exec(ctx, r.sessionsTable(query), v.Session.UserId, v.Session.Token, v.Session.CreatedAt, v.Session.ExpiresAt)

		return

	default:
		return errors.New("unknown snapshot item")
	}
}

func (r *Dumper) sessionsTable(query string) string {
	return fmt.Sprintf(query, r.sessionsTableName)
}

