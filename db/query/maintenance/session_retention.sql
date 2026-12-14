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

-- name: PurgeSignInBrowsers :execrows
DELETE FROM user_sign_in_browsers
WHERE (user_id, browser_hash) IN (
    SELECT user_id, browser_hash
    FROM user_sign_in_browsers
    WHERE last_seen_at <= statement_timestamp() - interval '90 days'
    ORDER BY last_seen_at
    LIMIT 500
    FOR UPDATE SKIP LOCKED
);
