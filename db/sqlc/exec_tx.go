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

	// A canceled request must not prevent rollback and connection release.
	// A rollback after a successful commit returns ErrTxClosed.
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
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
