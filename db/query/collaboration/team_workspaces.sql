-- name: CreateTeamWorkspace :one
-- Caller locks the owned team row in the same transaction.
INSERT INTO workspaces (owner_team_id, kind, name, logo_color)
SELECT t.id, 'team', sqlc.arg(name)::text, sqlc.arg(logo_color)::text
FROM teams t
WHERE t.id = sqlc.arg(team_id)::bigint
    AND t.owner_user_id = sqlc.arg(user_id)::bigint
RETURNING id;

-- name: ListTeamWorkspaces :many
-- Team roles are the only source of collective working access.
SELECT jsonb_build_object(
    'id', w.id::text,
    'name', w.name,
    'kind', w.kind,
    'tagline', w.tagline,
    'logoColor', w.logo_color,
    'ownerTeamID', w.owner_team_id::text,
    'role', CASE
        WHEN t.owner_user_id = sqlc.arg(user_id)::bigint THEN 'owner'
        ELSE m.role
    END
)::jsonb AS data
FROM workspaces w
JOIN teams t ON t.id = w.owner_team_id
LEFT JOIN team_members m ON m.team_id = t.id
    AND m.user_id = sqlc.arg(user_id)::bigint
WHERE t.id = sqlc.arg(team_id)::bigint
    AND (
        t.owner_user_id = sqlc.arg(user_id)::bigint
        OR m.role IN ('admin', 'member')
    )
ORDER BY w.id;

-- name: DeleteTeamFoundationWorkspaces :exec
-- Caller holds Team lock and has checked CanDeleteTeam. No learning tables exist.
WITH deleted AS (
    DELETE FROM workspaces
    WHERE owner_team_id = sqlc.arg(team_id)::bigint
    RETURNING id
)
DELETE FROM workspace_session_grants
WHERE workspace_id IN (
    SELECT id
    FROM deleted
);

-- name: GetWorkspaceTeamID :one
SELECT COALESCE(owner_team_id, 0)::bigint
FROM workspaces
WHERE id = sqlc.arg(id)::bigint;

-- name: ListOwnedWorkspaceIDs :many
SELECT id
FROM workspaces
WHERE owner_team_id = sqlc.arg(team_id)::bigint
ORDER BY id;
