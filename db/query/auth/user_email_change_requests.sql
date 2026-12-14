-- name: GetEmailChangeRequest :one
SELECT *
FROM user_email_change_requests
WHERE session_id = $1;

-- name: UpsertEmailChangeRequest :exec
INSERT INTO user_email_change_requests (session_id, old_email, new_email, link_hash, expires_at)
VALUES (
    sqlc.arg(session_id),
    sqlc.arg(old_email),
    sqlc.arg(new_email),
    sqlc.arg(link_hash),
    sqlc.arg(expires_at)
)
ON CONFLICT (session_id) DO UPDATE
SET
    old_email = EXCLUDED.old_email,
    new_email = EXCLUDED.new_email,
    link_hash = EXCLUDED.link_hash,
    expires_at = EXCLUDED.expires_at,
    sent_at = statement_timestamp();

-- name: DeleteUserEmailChangeRequests :exec
DELETE FROM user_email_change_requests
WHERE session_id IN (
    SELECT id
    FROM user_sessions
    WHERE user_id = $1
);

-- name: UpdateUserEmail :one
WITH updated_user AS (
    UPDATE users
    SET
        email = sqlc.arg(new_email)::text,
        email_verified_at = statement_timestamp(),
        google_auto_link_allowed = FALSE,
        updated_at = statement_timestamp()
    WHERE id = sqlc.arg(id)::bigint
        AND email = sqlc.arg(old_email)::text
    RETURNING id
),
recorded_security_event AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT id, 'email.changed'
    FROM updated_user
)
SELECT count(*)::bigint AS affected
FROM updated_user;

-- name: PurgeEmailChangeRequests :execrows
WITH active_sessions AS (
    SELECT s.id, s.user_id, s.token_hash
    FROM user_sessions s
    JOIN users u ON u.id = s.user_id
    WHERE s.revoked_at IS NULL
        AND s.expires_at > statement_timestamp()
        AND s.idle_expires_at > statement_timestamp()
        AND u.email_verified_at IS NOT NULL
)
DELETE FROM user_email_change_requests
WHERE session_id IN (
    SELECT session_id
    FROM user_email_change_requests
    WHERE expires_at <= statement_timestamp()
        OR session_id NOT IN (
            SELECT id
            FROM active_sessions
        )
    LIMIT 500
    FOR UPDATE SKIP LOCKED
);
