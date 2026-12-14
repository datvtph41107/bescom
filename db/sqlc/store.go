package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Store is the single entry point for generated queries and transactions.
// Queries used inside ExecTx must come from its callback, not the pool.
type Store interface {
	Querier
	ExecTx(ctx context.Context, fn func(*Queries) error) error
}

type SQLStore struct {
	connPool *pgxpool.Pool
	*Queries
}

func NewStore(connPool *pgxpool.Pool) Store {
	return &SQLStore{
		connPool: connPool,
		Queries:  New(connPool),
	}
}

var _ Store = (*SQLStore)(nil)
