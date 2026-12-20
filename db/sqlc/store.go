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
	connPool     *pgxpool.Pool
	traceAcquire bool
	*Queries
}

func NewStore(connPool *pgxpool.Pool) Store {
	_, traceAcquire := connPool.Config().ConnConfig.Tracer.(pgxpool.AcquireTracer)
	return &SQLStore{
		connPool:     connPool,
		traceAcquire: traceAcquire,
		Queries:      New(connPool),
	}
}

type acquireCallerKey struct{}

func (store *SQLStore) acquireContext(ctx context.Context, caller string) context.Context {
	if !store.traceAcquire {
		return ctx
	}
	return context.WithValue(ctx, acquireCallerKey{}, caller)
}

// AcquireCaller reports the store operation that requested a pool connection.
// Only the store sets this value. Unmarked pool users have no known caller.
func AcquireCaller(ctx context.Context) string {
	if caller, ok := ctx.Value(acquireCallerKey{}).(string); ok {
		return caller
	}
	return "-"
}

// Pool.QueryRow acquires before pgx starts tracing the generated statement.
// Scope each label to its call, leaving the request and tx-bound Queries alone.
func (store *SQLStore) GetBoundBrowserSession(ctx context.Context, arg GetBoundBrowserSessionParams) (UserSession, error) {
	return store.Queries.GetBoundBrowserSession(store.acquireContext(ctx, BoundBrowserSessionOperation), arg)
}

func (store *SQLStore) GetSessionUser(ctx context.Context, tokenHash []byte) (User, error) {
	return store.Queries.GetSessionUser(store.acquireContext(ctx, sessionUserOperation), tokenHash)
}

var _ Store = (*SQLStore)(nil)
