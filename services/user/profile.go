package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/util"

	"github.com/jackc/pgx/v5"
)

// GetPublicProfile accepts a username as typed by a visitor. A missing, private
// or unverified account gives util.ErrNotExist, so callers cannot tell them apart.
func GetPublicProfile(ctx context.Context, q *sqlc.Queries, username string) (sqlc.GetPublicProfileRow, error) {
	username = normalizeUsername(username)
	if !validUsername(username) {
		return sqlc.GetPublicProfileRow{}, util.ErrNotExist
	}
	profile, err := q.GetPublicProfile(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return profile, util.ErrNotExist
	}
	if err != nil {
		return profile, fmt.Errorf("get public profile: %w", err)
	}
	return profile, nil
}
