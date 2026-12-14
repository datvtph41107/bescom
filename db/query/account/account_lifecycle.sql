-- name: CountTeamResponsibilities :one
SELECT (
    (
        SELECT count(*)
        FROM teams t
        WHERE t.owner_user_id = sqlc.arg(user_id)::bigint
    ) + (
        SELECT count(*)
        FROM team_members m
        WHERE m.user_id = sqlc.arg(user_id)::bigint
    )
)::bigint AS count;

-- name: DeleteAccountWorkspaceDataAndInvitations :exec
-- This operation runs under the account identity lock. Explicitly clean
-- personal_workspaces reader data that previously relied on cascading foreign keys.
WITH personal_workspaces AS (
    SELECT id
    FROM workspaces
    WHERE owner_user_id = sqlc.arg(user_id)::bigint
        AND kind = 'personal'
),
owned_resources AS (
    SELECT id
    FROM resources
    WHERE owner_user_id = sqlc.arg(user_id)::bigint
),
deleted_notes AS (
    DELETE FROM workspace_notes
    WHERE author_user_id = sqlc.arg(user_id)::bigint
        OR workspace_id IN (
            SELECT id
            FROM personal_workspaces
        )
        OR resource_id IN (
            SELECT id
            FROM owned_resources
        )
),
deleted_workspace_resources AS (
    DELETE FROM workspace_resources
    WHERE workspace_id IN (
        SELECT id
        FROM personal_workspaces
    )
        OR resource_id IN (
            SELECT id
            FROM owned_resources
        )
),
deleted_resources AS (
    DELETE FROM resources
    WHERE id IN (
        SELECT id
        FROM owned_resources
    )
),
deleted_grants AS (
    DELETE FROM workspace_session_grants
    WHERE workspace_id IN (
        SELECT id
        FROM personal_workspaces
    )
),
deleted_invitations AS (
    DELETE FROM team_invitations
    WHERE user_id = sqlc.arg(user_id)::bigint
        OR inviter_user_id = sqlc.arg(user_id)::bigint
)
DELETE FROM workspaces
WHERE id IN (
    SELECT id
    FROM personal_workspaces
);

-- name: DeleteAccountOAuthRequests :exec
DELETE FROM google_oauth_requests
WHERE session_hash IN (
    SELECT token_hash
    FROM user_sessions
    WHERE user_id = sqlc.arg(user_id)::bigint
);

-- name: DeleteAccountOAuthMappings :exec
WITH changed AS (
    DELETE FROM user_oauth_accounts
    WHERE user_id = sqlc.arg(user_id)::bigint
    RETURNING user_id, provider
)
INSERT INTO user_security_events (user_id, event)
SELECT user_id, 'google.unlinked'
FROM changed
WHERE provider = 'google';

-- name: DeleteAccountProfile :exec
DELETE FROM user_profiles
WHERE user_id = sqlc.arg(user_id)::bigint;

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

-- name: DeleteCanonicalUser :one
WITH deleted_user AS (
    -- Last-line integrity guard: do not erase identity while an ownership
    -- or membership reference survives, including malformed legacy rows.
    -- Caller already holds the user row lock and has removed personal data.
    DELETE FROM users u
    WHERE u.id = sqlc.arg(id)::bigint
        AND NOT EXISTS (
            SELECT 1
            FROM workspaces w
            WHERE w.owner_user_id = u.id
        )
        AND NOT EXISTS (
            SELECT 1
            FROM teams t
            WHERE t.owner_user_id = u.id
        )
        AND NOT EXISTS (
            SELECT 1
            FROM team_members m
            WHERE m.user_id = u.id
        )
        AND NOT EXISTS (
            SELECT 1
            FROM resources r
            WHERE r.owner_user_id = u.id
        )
        AND NOT EXISTS (
            SELECT 1
            FROM workspace_notes n
            WHERE n.author_user_id = u.id
        )
        AND NOT EXISTS (
            SELECT 1
            FROM team_invitations i
            WHERE i.user_id = u.id
                OR i.inviter_user_id = u.id
        )
    RETURNING id
),
deleted_registrations AS (
    DELETE FROM user_registrations
    WHERE verified_user_id IN (
        SELECT id
        FROM deleted_user
    )
),
deleted_notification_preferences AS (
    DELETE FROM user_notification_preferences
    WHERE user_id IN (
        SELECT id
        FROM deleted_user
    )
),
recorded_security_event AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT id, 'account.deleted'
    FROM deleted_user
)
SELECT count(*)::bigint AS affected
FROM deleted_user;

-- name: PutAccountDeletionGuard :exec
INSERT INTO account_deletion_guards (identity_hash, expires_at)
VALUES (sqlc.arg(identity_hash)::bytea, statement_timestamp() + interval '10 minutes')
ON CONFLICT (identity_hash) DO UPDATE
SET
    expires_at = EXCLUDED.expires_at;

-- name: AccountDeletionGuardActive :one
SELECT EXISTS (
    SELECT 1
    FROM account_deletion_guards
    WHERE identity_hash = sqlc.arg(identity_hash)::bytea
        AND expires_at > statement_timestamp()
) AS active;
