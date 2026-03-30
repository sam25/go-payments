package service

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store is the data access layer interface used by all services.
//
// ExecTx wraps a set of operations in a single atomic database transaction.
// Once sqlc generates internal/db/sqlc, this interface will be expanded to
// embed sqlc.Querier, giving all services access to type-safe query methods
// alongside transaction support — through a single interface.
type Store interface {
	// ExecTx runs fn inside a single database transaction.
	// If fn returns nil, the transaction is committed.
	// If fn returns an error, the transaction is rolled back automatically.
	ExecTx(ctx context.Context, fn func(Store) error) error
}

// SQLStore is the concrete Store backed by a PostgreSQL connection pool.
// pgxpool.Pool manages multiple connections for concurrent request handling.
type SQLStore struct {
	pool *pgxpool.Pool
}

// NewSQLStore creates a SQLStore backed by the given connection pool.
func NewSQLStore(pool *pgxpool.Pool) *SQLStore {
	return &SQLStore{pool: pool}
}

// ExecTx runs fn inside a single database transaction.
//
// Go pattern — callback for resource management: passing fn as a callback
// (rather than returning a tx for the caller to manage) ensures that commit
// and rollback always happen. There is no "forgot to call tx.Commit()" bug
// because the caller never holds the transaction directly.
func (s *SQLStore) ExecTx(ctx context.Context, fn func(Store) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	// txStore wraps the live transaction so fn's queries run inside it.
	txStore := &txStore{tx: tx}
	if err := fn(txStore); err != nil {
		_ = tx.Rollback(ctx) // best-effort; original error is returned
		return err
	}

	return tx.Commit(ctx)
}

// txStore is a Store scoped to a single pgx.Tx.
// It satisfies Store so it can be passed as the argument to fn in ExecTx.
type txStore struct {
	tx pgx.Tx
}

// ExecTx on a txStore does not start a new transaction — it reuses the
// existing one. PostgreSQL does not support true nested transactions
// (savepoints are the workaround, added when needed).
func (t *txStore) ExecTx(ctx context.Context, fn func(Store) error) error {
	return fn(t)
}
