package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/datvtph41107/bescom/models/db"
	"github.com/datvtph41107/bescom/modules/util"

	"github.com/jackc/pgx/v5"
)

// PublicProfile holds only what its owner chose to publish.
type PublicProfile struct {
	Username        string
	DisplayName     string
	Bio             string
	Website         string
	TwitterUsername string
	GithubUsername  string
}

// The SQL of GetPublicProfile in db/query/account/user_profiles.sql. A test
// compares both until sqlc output is part of the build.
const getPublicProfile = `
SELECT
    u.username::text AS username,
    u.display_name,
    p.bio,
    p.website,
    p.twitter_username,
    p.github_username
FROM user_profiles p
JOIN users u ON u.id = p.user_id
WHERE p.is_public
    AND u.id = (
        SELECT id
        FROM users
        WHERE username = $1::text
    )
    AND u.email_verified_at IS NOT NULL`

// GetPublicProfile returns util.ErrNotExist for a missing, private or unverified
// account, so callers cannot tell these cases apart.
func GetPublicProfile(ctx context.Context, e db.Engine, username string) (*PublicProfile, error) {
	rows, err := e.Query(ctx, getPublicProfile, username)
	if err != nil {
		return nil, fmt.Errorf("get public profile: %w", err)
	}
	profile, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[PublicProfile])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("get public profile: %w", util.ErrNotExist)
	}
	if err != nil {
		return nil, fmt.Errorf("get public profile: %w", err)
	}
	return profile, nil
}
