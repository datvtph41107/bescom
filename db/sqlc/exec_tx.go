package db

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

// ExecTx binds every callback query to the same PostgreSQL transaction.
// The caller supplies the operation's deadline and owns business decisions.
func (store *SQLStore) ExecTx(ctx context.Context, fn func(*Queries) error) error {
	tx, err := store.connPool.Begin(ctx)
	if err != nil {
		return err
	}

	// Keep trace values but detach rollback from request cancellation.
	// A rollback after a successful commit returns ErrTxClosed.
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := tx.Rollback(cleanupCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Print("PostgreSQL transaction rollback failed")
		}
	}()

	if err := fn(New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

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
