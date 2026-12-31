// Handwritten in the shape that sqlc v1.32.0 generates, because sqlc has not run
// for this configuration yet. "make sqlc" replaces this file.

package sqlc

import (
	"context"
)

const getPublicProfile = `-- name: GetPublicProfile :one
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
    AND u.email_verified_at IS NOT NULL
`

type GetPublicProfileRow struct {
	Username        string
	DisplayName     string
	Bio             string
	Website         string
	TwitterUsername string
	GithubUsername  string
}

func (q *Queries) GetPublicProfile(ctx context.Context, username string) (GetPublicProfileRow, error) {
	row := q.db.QueryRow(ctx, getPublicProfile, username)
	var i GetPublicProfileRow
	err := row.Scan(
		&i.Username,
		&i.DisplayName,
		&i.Bio,
		&i.Website,
		&i.TwitterUsername,
		&i.GithubUsername,
	)
	return i, err
}

const upsertUserProfile = `-- name: UpsertUserProfile :exec
INSERT INTO user_profiles (user_id, occupation)
VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE
SET
    occupation = EXCLUDED.occupation
`

type UpsertUserProfileParams struct {
	UserID     int64
	Occupation string
}

func (q *Queries) UpsertUserProfile(ctx context.Context, arg UpsertUserProfileParams) error {
	_, err := q.db.Exec(ctx, upsertUserProfile, arg.UserID, arg.Occupation)
	return err
}
