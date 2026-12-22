package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/users"
	"github.com/bd878/gallery/server/users/pkg/model"
)

type dumperPool interface {
	BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error)
}

type snapshotQuery struct {
	table string
	sql   string
	scan  func(pgx.Row) (*users.UsersSnapshot, error)
}

type UsersDumper struct {
	pool              dumperPool
	usersTableName    string
	premiumsTableName string

	ctx     context.Context
	readTx  pgx.Tx
	queries []snapshotQuery
	rows    pgx.Rows
}

func NewUsersDumper(pool dumperPool, usersTableName, premiumsTableName string) *UsersDumper {
	return &UsersDumper{
		pool:              pool,
		usersTableName:    usersTableName,
		premiumsTableName: premiumsTableName,
	}
}

func (r *UsersDumper) Open(ctx context.Context) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return fmt.Errorf("begin users snapshot: %w", err)
	}

	r.ctx = ctx
	r.readTx = tx

	r.queries = []snapshotQuery{
		{
			table: r.usersTableName,
			sql:   "SELECT id, login, salt, metadata, blocked, created_at, updated_at FROM %s",
			scan:  scanUser,
		},
		{
			table: r.premiumsTableName,
			sql:   "SELECT id, invoice_id, created_at, expires_at FROM %s",
			scan:  scanPremium,
		},
	}

	// PostgreSQL fixes the view for both tables at the first SELECT.
	if err := r.openQuery(); err != nil {
		if closeErr := r.Close(); closeErr != nil {
			return errors.Join(err, closeErr)
		}

		return err
	}

	return nil
}

func (r *UsersDumper) openQuery() error {
	q := r.queries[0]

	rows, err := r.readTx.Query(r.ctx, fmt.Sprintf(q.sql, q.table))
	if err != nil {
		return fmt.Errorf("query %s for users snapshot: %w", q.table, err)
	}

	r.rows = rows

	return nil
}

func (r *UsersDumper) Read() (*users.UsersSnapshot, error) {
	for r.rows != nil {
		q := r.queries[0]

		if r.rows.Next() {
			item, err := q.scan(r.rows)
			if err != nil {
				return nil, fmt.Errorf("scan %s for users snapshot: %w", q.table, err)
			}

			return item, nil
		}

		if err := r.rows.Err(); err != nil {
			return nil, fmt.Errorf("read %s for users snapshot: %w", q.table, err)
		}

		r.rows = nil
		r.queries = r.queries[1:]

		if len(r.queries) == 0 {
			err := r.readTx.Commit(r.ctx)
			r.readTx = nil

			if err != nil {
				return nil, fmt.Errorf("finish users snapshot: %w", err)
			}

			break
		}

		if err := r.openQuery(); err != nil {
			return nil, err
		}
	}

	return nil, io.EOF
}

func (r *UsersDumper) Close() error {
	r.ctx = nil
	r.queries = nil

	if r.rows != nil {
		r.rows.Close()
		r.rows = nil
	}

	if r.readTx == nil {
		return nil
	}

	err := r.readTx.Rollback(context.Background())
	r.readTx = nil

	return err
}

func scanUser(row pgx.Row) (*users.UsersSnapshot, error) {
	user := &users.UserSnapshotItem{}
	var createdAt, updatedAt time.Time

	err := row.Scan(&user.Id, &user.Login, &user.HashedPassword, &user.Metadata, &user.Blocked, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	user.CreatedAt = createdAt.Format(time.RFC3339Nano)
	user.UpdatedAt = updatedAt.Format(time.RFC3339Nano)

	return &users.UsersSnapshot{
		Item: &users.UsersSnapshot_User{User: user},
	}, nil
}

func scanPremium(row pgx.Row) (*users.UsersSnapshot, error) {
	premium := &users.PremiumSnapshotItem{}
	var createdAt, expiresAt time.Time

	err := row.Scan(&premium.Id, &premium.InvoiceId, &createdAt, &expiresAt)
	if err != nil {
		return nil, err
	}

	premium.CreatedAt = createdAt.Format(time.RFC3339Nano)
	premium.ExpiresAt = expiresAt.Format(time.RFC3339Nano)

	return &users.UsersSnapshot{
		Item: &users.UsersSnapshot_Premium{Premium: premium},
	}, nil
}

type restoreTxKey struct{}

func (r *UsersDumper) WithRestoreTx(ctx context.Context, restore func(context.Context) error) error {
	return pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		// DELETE keeps the old rows visible to snapshots still reading users.
		if _, err := tx.Exec(ctx, fmt.Sprintf("DELETE FROM %s", r.premiumsTableName)); err != nil {
			return fmt.Errorf("clear premiums for snapshot restore: %w", err)
		}

		// The migration owns the public account, which is absent from snapshots.
		query := fmt.Sprintf("DELETE FROM %s WHERE id <> $1", r.usersTableName)
		if _, err := tx.Exec(ctx, query, model.PublicUserID); err != nil {
			return fmt.Errorf("clear users for snapshot restore: %w", err)
		}

		return restore(context.WithValue(ctx, restoreTxKey{}, tx))
	})
}

func (r *UsersDumper) Restore(ctx context.Context, snapshot *users.UsersSnapshot) error {
	tx, ok := ctx.Value(restoreTxKey{}).(pgx.Tx)
	if !ok {
		return errors.New("users snapshot restore requires a transaction")
	}

	switch v := snapshot.GetItem().(type) {
	case *users.UsersSnapshot_User:
		user := v.User
		if user.Id == model.PublicUserID {
			return nil
		}

		const query = "INSERT INTO %s(id, login, salt, metadata, blocked, created_at, updated_at) " +
			"VALUES ($1, $2, $3, $4, $5, $6, $7)"

		_, err := tx.Exec(ctx, fmt.Sprintf(query, r.usersTableName), user.Id, user.Login, user.HashedPassword,
			user.Metadata, user.Blocked, user.CreatedAt, user.UpdatedAt)

		return err

	case *users.UsersSnapshot_Premium:
		const query = "INSERT INTO %s(id, invoice_id, created_at, expires_at) VALUES ($1, $2, $3, $4)"

		premium := v.Premium
		_, err := tx.Exec(ctx, fmt.Sprintf(query, r.premiumsTableName), premium.Id, premium.InvoiceId,
			premium.CreatedAt, premium.ExpiresAt)

		return err

	default:
		return errors.New("unknown users snapshot item")
	}
}
