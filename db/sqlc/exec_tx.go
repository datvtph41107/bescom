package db

import (
	"context"
	"errors"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/reqctx"
	"github.com/jackc/pgx/v5"
)

// ExecTx binds every callback query to the same PostgreSQL transaction.
// The caller supplies the operation's deadline and owns business decisions.
func (store *SQLStore) ExecTx(ctx context.Context, fn func(*Queries) error) error {
	tx, err := store.connPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer rollbackTx(ctx, tx)

	if err := fn(New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return &CommitError{cause: err}
	}
	return nil
}

// Cleanup must survive request cancellation and preserve the original result.
func rollbackTx(ctx context.Context, tx pgx.Tx) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	// A deferred rollback after commit normally returns ErrTxClosed.
	if err := tx.Rollback(cleanupCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		log.Error("PostgreSQL transaction rollback failed type=%T request_id=%s", err, reqctx.RequestID(cleanupCtx))
	}
}

// CommitError identifies the phase without exposing driver diagnostics.
// Callers can still inspect the original error with errors.Is and errors.As.
type CommitError struct{ cause error }

func (*CommitError) Error() string   { return "PostgreSQL commit failed" }
func (e *CommitError) Unwrap() error { return e.cause }

const serializeIdentityChangeSQL = "SELECT pg_advisory_xact_lock(hashtextextended($1::text, 0))"

// SerializeIdentityChange takes a transaction-scoped advisory lock before the
// caller reads the identity again in a fresh statement snapshot.
func (q *Queries) SerializeIdentityChange(ctx context.Context, key string) error {
	tx, ok := q.db.(pgx.Tx)
	if !ok {
		return errors.New("serializing an identity change requires a transaction")
	}
	_, err := tx.Exec(ctx, serializeIdentityChangeSQL, key)
	return err
}
