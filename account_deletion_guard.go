package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/jackc/pgx/v5"
)

func (a *authService) accountDeletionGuardKey(kind, value string) []byte {
	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte("account-deletion:v1\x00" + kind + "\x00" + value))
	return mac.Sum(nil)
}

func (a *authService) recordAccountDeletionGuards(ctx context.Context, q *db.Queries, user db.User) error {
	if err := q.PutAccountDeletionGuard(ctx, a.accountDeletionGuardKey("email", user.Email)); err != nil {
		return err
	}
	account, err := q.GetUserOAuthAccount(ctx, db.GetUserOAuthAccountParams{UserID: user.ID, Provider: googleProvider})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return q.PutAccountDeletionGuard(ctx, a.accountDeletionGuardKey("google", account.ProviderUserID))
}

func (a *authService) hasGoogleAccountDeletionGuard(ctx context.Context, q *db.Queries, email, subject string) (bool, error) {
	for _, key := range [][]byte{a.accountDeletionGuardKey("email", email), a.accountDeletionGuardKey("google", subject)} {
		active, err := q.AccountDeletionGuardActive(ctx, key)
		if err != nil || active {
			return active, err
		}
	}
	return false, nil
}
