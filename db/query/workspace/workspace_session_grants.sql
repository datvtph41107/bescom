-- name: IssueWorkspaceGrant :execrows
WITH eligible_grant AS (
    SELECT
        w.id AS workspace_id,
        s.id AS session_id,
        LEAST(s.expires_at, s.authenticated_at + interval '12 hours') AS expires_at
    FROM workspaces w
    CROSS JOIN user_sessions s
    JOIN users u ON u.id = s.user_id
    WHERE w.id = sqlc.arg(workspace_id)::bigint
        AND w.kind = 'team'
        AND s.id = sqlc.arg(session_id)::bigint
        AND s.revoked_at IS NULL
        AND s.expires_at > statement_timestamp()
        AND s.idle_expires_at > statement_timestamp()
        AND u.email_verified_at IS NOT NULL
        AND s.authenticated_at + interval '12 hours' > statement_timestamp()
        AND w.owner_team_id IS NOT NULL
        AND (
            EXISTS (
                SELECT 1
                FROM teams t
                WHERE t.id = w.owner_team_id
                    AND t.owner_user_id = s.user_id
            )
            OR EXISTS (
                SELECT 1
                FROM team_members m
                WHERE m.team_id = w.owner_team_id
                    AND m.user_id = s.user_id
                    AND m.role IN ('admin', 'member')
            )
        )
)
INSERT INTO workspace_session_grants (workspace_id, session_id, expires_at)
SELECT workspace_id, session_id, expires_at
FROM eligible_grant
ON CONFLICT (workspace_id, session_id) DO NOTHING;

-- name: GetActiveWorkspaceGrantDeadline :one
SELECT g.expires_at
FROM workspace_session_grants g
JOIN user_sessions s ON s.id = g.session_id
JOIN users u ON u.id = s.user_id
JOIN workspaces w ON w.id = g.workspace_id
WHERE g.workspace_id = sqlc.arg(workspace_id)::bigint
    AND g.session_id = sqlc.arg(session_id)::bigint
    AND g.revoked_at IS NULL
    AND g.expires_at > statement_timestamp()
    AND w.kind = 'team'
    AND w.owner_team_id IS NOT NULL
    AND (
        EXISTS (
            SELECT 1
            FROM teams t
            WHERE t.id = w.owner_team_id
                AND t.owner_user_id = s.user_id
        )
        OR EXISTS (
            SELECT 1
            FROM team_members m
            WHERE m.team_id = w.owner_team_id
                AND m.user_id = s.user_id
                AND m.role IN ('admin', 'member')
        )
    )
    AND s.revoked_at IS NULL
    AND s.expires_at > statement_timestamp()
    AND s.idle_expires_at > statement_timestamp()
    AND u.email_verified_at IS NOT NULL;

-- name: RevokeWorkspaceUserGrants :exec
-- Insert terminal markers even for eligible user_sessions that have not opened this team.
-- A revoked grant cannot be reissued on the same session.
INSERT INTO workspace_session_grants (workspace_id, session_id, expires_at, revoked_at)
SELECT
    sqlc.arg(workspace_id)::bigint,
    s.id,
    LEAST(s.expires_at, s.authenticated_at + interval '12 hours'),
    statement_timestamp()
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.user_id = sqlc.arg(user_id)::bigint
    AND s.revoked_at IS NULL
    AND s.expires_at > statement_timestamp()
    AND s.idle_expires_at > statement_timestamp()
    AND u.email_verified_at IS NOT NULL
    AND s.authenticated_at + interval '12 hours' > statement_timestamp()
ON CONFLICT (workspace_id, session_id) DO UPDATE
SET
    revoked_at = EXCLUDED.revoked_at
WHERE workspace_session_grants.revoked_at IS NULL;
