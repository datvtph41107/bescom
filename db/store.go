package db

import (
	"context"
	"fmt"
	"time"

	"github.com/datvtph41107/bescom/db/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const rollbackTimeout = 5 * time.Second

// Store runs the queries that sqlc generates from db/query.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}

// ExecTx commits when fn returns nil and rolls back otherwise. Use only q inside
// fn: the store would wait for a second connection while holding the first.
func (s *Store) ExecTx(ctx context.Context, fn func(q *sqlc.Queries) error) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire connection: %w", err)
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer rollback(ctx, tx)

	if err := fn(sqlc.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// rollback does nothing after a commit. It outlives the request, so a client that
// leaves between two queries does not cost a connection.
func rollback(ctx context.Context, tx pgx.Tx) {
	if tx.Conn().IsClosed() {
		return // PostgreSQL has already discarded the transaction.
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
	defer cancel()
	_ = tx.Rollback(ctx) // The database log reports a failure.
}
