-- name: CreateSession :one
INSERT INTO user_sessions (
    user_id,
    token_hash,
    expires_at,
    auth_method,
    user_agent,
    created_at,
    authenticated_at,
    last_seen_at,
    idle_expires_at,
    session_mode,
    idle_timeout_seconds
)
VALUES (
    sqlc.arg(user_id),
    sqlc.arg(token_hash),
    statement_timestamp() + CASE
        WHEN sqlc.arg(session_mode)::text = 'remembered' THEN interval '2160 hours'
        ELSE interval '12 hours'
    END,
    sqlc.arg(auth_method),
    sqlc.arg(user_agent),
    statement_timestamp(),
    statement_timestamp(),
    statement_timestamp(),
    statement_timestamp() + CASE
        WHEN sqlc.arg(session_mode)::text = 'remembered' THEN interval '720 hours'
        ELSE interval '30 minutes'
    END,
    sqlc.arg(session_mode)::text,
    CASE
        WHEN sqlc.arg(session_mode)::text = 'remembered' THEN 2592000
        ELSE 1800
    END
)
RETURNING *;

-- name: GetSessionUser :one
-- Resolve the token across all user_sessions before checking validity.
-- Ambiguous tokens fail closed even if only one matching session is active.
SELECT u.*
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.id = (
    SELECT id
    FROM user_sessions
    WHERE token_hash = sqlc.arg(token_hash)::bytea
)
    AND s.revoked_at IS NULL
    AND s.expires_at > statement_timestamp()
    AND s.idle_expires_at > statement_timestamp()
    AND u.email_verified_at IS NOT NULL;

-- name: GetActiveSession :one
SELECT s.*
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.id = (
    SELECT id
    FROM user_sessions
    WHERE token_hash = sqlc.arg(token_hash)::bytea
)
    AND s.revoked_at IS NULL
    AND s.expires_at > statement_timestamp()
    AND s.idle_expires_at > statement_timestamp()
    AND u.email_verified_at IS NOT NULL;

-- name: GetSessionByToken :one
SELECT s.*
FROM user_sessions s
WHERE s.id = (
    SELECT id
    FROM user_sessions
    WHERE token_hash = sqlc.arg(token_hash)::bytea
);

-- name: ListActiveSessions :many
SELECT s.*
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.user_id = sqlc.arg(user_id)::bigint
    AND s.revoked_at IS NULL
    AND s.expires_at > statement_timestamp()
    AND s.idle_expires_at > statement_timestamp()
    AND u.email_verified_at IS NOT NULL
ORDER BY s.last_seen_at DESC, s.id DESC;

-- name: RevokeSessionByID :one
-- Apply active conditions to the UPDATE target, not a separate session snapshot.
WITH revoked_sessions AS (
    UPDATE user_sessions AS s
    SET
        revoked_at = statement_timestamp(),
        revoke_reason = sqlc.arg(reason)::text
    WHERE s.id = sqlc.arg(id)
        AND s.user_id = sqlc.arg(user_id)
        AND s.revoked_at IS NULL
        AND s.expires_at > statement_timestamp()
        AND s.idle_expires_at > statement_timestamp()
        AND EXISTS (
            SELECT 1
            FROM users u
            WHERE u.id = s.user_id
                AND u.email_verified_at IS NOT NULL
        )
    RETURNING user_id
),
recorded_security_event AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT user_id, 'session.revoked'
    FROM revoked_sessions
)
SELECT count(*)::bigint AS affected
FROM revoked_sessions;

-- name: RevokeOtherSessions :one
WITH revoked_sessions AS (
    UPDATE user_sessions AS s
    SET
        revoked_at = statement_timestamp(),
        revoke_reason = 'revoked_by_user'
    WHERE s.user_id = sqlc.arg(user_id)
        AND s.id <> sqlc.arg(current_id)
        AND s.revoked_at IS NULL
        AND s.expires_at > statement_timestamp()
        AND s.idle_expires_at > statement_timestamp()
        AND EXISTS (
            SELECT 1
            FROM users u
            WHERE u.id = s.user_id
                AND u.email_verified_at IS NOT NULL
        )
    RETURNING user_id
),
recorded_security_event AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT user_id, 'session.revoked'
    FROM revoked_sessions
)
SELECT count(*)::bigint AS affected
FROM revoked_sessions;

-- name: RevokeUserSessions :one
WITH revoked_sessions AS (
    UPDATE user_sessions AS s
    SET
        revoked_at = statement_timestamp(),
        revoke_reason = sqlc.arg(reason)::text
    WHERE s.user_id = sqlc.arg(user_id)
        AND s.revoked_at IS NULL
        AND s.expires_at > statement_timestamp()
        AND s.idle_expires_at > statement_timestamp()
        AND EXISTS (
            SELECT 1
            FROM users u
            WHERE u.id = s.user_id
                AND u.email_verified_at IS NOT NULL
        )
    RETURNING user_id
),
recorded_security_event AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT user_id, 'session.revoked'
    FROM revoked_sessions
)
SELECT count(*)::bigint AS affected
FROM revoked_sessions;

-- name: TouchSession :exec
UPDATE user_sessions AS s
SET
    last_seen_at = statement_timestamp(),
    idle_expires_at = LEAST(
        s.expires_at,
        statement_timestamp() + make_interval(secs => s.idle_timeout_seconds)
    )
WHERE s.id = sqlc.arg(id)
    AND s.revoked_at IS NULL
    AND s.expires_at > statement_timestamp()
    AND s.idle_expires_at > statement_timestamp()
    AND EXISTS (
        SELECT 1
        FROM users u
        WHERE u.id = s.user_id
            AND u.email_verified_at IS NOT NULL
    )
    AND s.last_seen_at <= statement_timestamp() - interval '60 seconds';

-- name: PurgeSessions :one
WITH deleted_sessions AS (
    DELETE FROM user_sessions
    WHERE id IN (
        SELECT id
        FROM user_sessions
        WHERE expires_at < statement_timestamp() - interval '30 days'
            OR idle_expires_at < statement_timestamp() - interval '30 days'
            OR revoked_at < statement_timestamp() - interval '30 days'
        LIMIT 500
        FOR UPDATE SKIP LOCKED
    )
    RETURNING id
),
deleted_reauthentication_proofs AS (
    DELETE FROM session_reauthentication_proofs
    WHERE session_id IN (
        SELECT id
        FROM deleted_sessions
    )
),
deleted_email_change_requests AS (
    DELETE FROM user_email_change_requests
    WHERE session_id IN (
        SELECT id
        FROM deleted_sessions
    )
),
deleted_workspace_grants AS (
    DELETE FROM workspace_session_grants
    WHERE session_id IN (
        SELECT id
        FROM deleted_sessions
    )
),
deleted_browser_contexts AS (
    DELETE FROM browser_contexts
    WHERE session_id IN (
        SELECT id
        FROM deleted_sessions
    )
)
SELECT count(*)::bigint AS affected
FROM deleted_sessions;

-- name: DeleteAccountSessions :exec
WITH deleted_sessions AS (
    DELETE FROM user_sessions
    WHERE user_id = sqlc.arg(user_id)::bigint
    RETURNING id
),
deleted_reauthentication_proofs AS (
    DELETE FROM session_reauthentication_proofs
    WHERE session_id IN (
        SELECT id
        FROM deleted_sessions
    )
),
deleted_email_change_requests AS (
    DELETE FROM user_email_change_requests
    WHERE session_id IN (
        SELECT id
        FROM deleted_sessions
    )
),
deleted_browser_contexts AS (
    DELETE FROM browser_contexts
    WHERE session_id IN (
        SELECT id
        FROM deleted_sessions
    )
)
DELETE FROM workspace_session_grants
WHERE session_id IN (
    SELECT id
    FROM deleted_sessions
);
