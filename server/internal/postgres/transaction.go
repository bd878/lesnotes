package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bd878/gallery/server/internal/di"
)

type transaction struct {
	pgx.Tx
}

// NewTransaction reserves a scoped transaction. WithTx opens it with the caller's context.
func NewTransaction(_ di.Container) (any, error) {
	return &transaction{}, nil
}

// WithTx runs a command in a fresh scope and commits only on success.
func WithTx(ctx context.Context, container di.Container, operation string, command func(context.Context) error) (err error) {
	ctx = container.Scoped(ctx)
	tx := di.Get(ctx, "tx").(*transaction)
	pool := container.Get("db").(*pgxpool.Pool)

	tx.Tx, err = pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin %s: %w", operation, err)
	}

	cleanup := context.Background()

	// Roll back on errors and let panics propagate after cleanup.
	closed := false
	defer func() {
		if closed {
			return
		}
		if rollbackErr := tx.Rollback(cleanup); rollbackErr != nil {
			err = errors.Join(err, fmt.Errorf("rollback: %w", rollbackErr))
		}
		if err != nil {
			slog.ErrorContext(ctx, "rollback transaction", "operation", operation, "error", err)
		}
	}()

	if err = command(ctx); err != nil {
		return err
	}

	err = tx.Commit(cleanup)
	closed = true // pgx closes the transaction even when Commit returns an error.
	if err != nil {
		slog.ErrorContext(ctx, "commit transaction failed", "operation", operation, "error", err)
		return err
	}
	slog.DebugContext(ctx, "committed transaction", "operation", operation)
	return nil
}
