package db

import (
	"github.com/datvtph41107/bescom/db/sqlc"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Store runs the queries that sqlc generates from db/query.
type Store struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: sqlc.New(pool), pool: pool}
}
