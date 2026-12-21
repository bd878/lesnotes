package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/internal/di"
)

// WithTx runs a command in a fresh scope and commits only on success.
func WithTx(ctx context.Context, container di.Container, operation string, command func(context.Context) error) (err error) {
	ctx = container.Scoped(ctx)
	tx := di.Get(ctx, "tx").(pgx.Tx)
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
