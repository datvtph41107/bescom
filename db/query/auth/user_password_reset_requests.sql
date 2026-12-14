-- name: GetPasswordResetLink :one
SELECT *
FROM user_password_reset_requests
WHERE user_id = $1;

-- name: UpsertPasswordResetLink :exec
INSERT INTO user_password_reset_requests (user_id, token_hash, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(expires_at))
ON CONFLICT (user_id) DO UPDATE
SET
    token_hash = EXCLUDED.token_hash,
    expires_at = EXCLUDED.expires_at,
    sent_at = NOW();

-- name: DeletePasswordResetLink :exec
DELETE FROM user_password_reset_requests
WHERE user_id = $1;
