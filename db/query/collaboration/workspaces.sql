-- name: CreatePersonalWorkspace :one
INSERT INTO workspaces (owner_user_id, kind, name, logo_color)
VALUES (
    sqlc.arg(user_id)::bigint,
    'personal',
    sqlc.arg(name)::text,
    COALESCE(NULLIF(sqlc.arg(logo_color)::text, ''), 'pink')
)
RETURNING id;

-- name: ListUserWorkspaces :many
SELECT jsonb_build_object(
    'id', w.id::text,
    'name', w.name,
    'kind', w.kind,
    'tagline', w.tagline,
    'logoColor', w.logo_color,
    'ownerTeamID', w.owner_team_id::text,
    'role', CASE
        WHEN w.owner_user_id = sqlc.arg(user_id)::bigint
            OR t.owner_user_id = sqlc.arg(user_id)::bigint
        THEN 'owner'
        ELSE m.role
    END
)::jsonb AS data
FROM workspaces w
LEFT JOIN teams t ON t.id = w.owner_team_id
LEFT JOIN team_members m ON m.team_id = t.id
    AND m.user_id = sqlc.arg(user_id)::bigint
WHERE (
    w.kind = 'personal'
    AND w.owner_user_id = sqlc.arg(user_id)::bigint
)
    OR (
        w.kind = 'team'
        AND (
            t.owner_user_id = sqlc.arg(user_id)::bigint
            OR m.role IN ('admin', 'member')
        )
    )
ORDER BY w.id;

-- name: LockWorkspace :one
SELECT id
FROM workspaces
WHERE id = sqlc.arg(id)::bigint
FOR UPDATE;

-- name: GetWorkspaceRole :one
SELECT (
    CASE
        WHEN w.kind = 'personal' AND w.owner_user_id = sqlc.arg(user_id)::bigint THEN 'owner'
        WHEN w.kind = 'team' AND t.owner_user_id = sqlc.arg(user_id)::bigint THEN 'owner'
        WHEN w.kind = 'team' AND m.role IN ('admin', 'member') THEN m.role
        ELSE ''
    END
)::text AS role
FROM workspaces w
LEFT JOIN teams t ON t.id = w.owner_team_id
LEFT JOIN team_members m ON m.team_id = t.id
    AND m.user_id = sqlc.arg(user_id)::bigint
WHERE w.id = sqlc.arg(workspace_id)::bigint;

-- name: GetWorkspaceKind :one
SELECT kind
FROM workspaces
WHERE id = sqlc.arg(id)::bigint;

-- name: GetWorkspaceView :one
SELECT jsonb_build_object(
    'id', w.id::text,
    'name', w.name,
    'kind', w.kind,
    'tagline', w.tagline,
    'logoColor', w.logo_color,
    'ownerUserID', w.owner_user_id::text,
    'ownerTeamID', w.owner_team_id::text
)::jsonb AS data
FROM workspaces w
WHERE w.id = sqlc.arg(id)::bigint;

-- name: RenameWorkspace :execrows
UPDATE workspaces
SET
    name = sqlc.arg(name)::text
WHERE id = sqlc.arg(id)::bigint;

-- name: DeletePersonalWorkspace :one
WITH deleted AS (
    DELETE FROM workspaces w
    WHERE w.id = sqlc.arg(id)::bigint
        AND w.kind = 'personal'
        AND w.owner_user_id = sqlc.arg(user_id)::bigint
        AND NOT EXISTS (
            SELECT 1
            FROM workspace_resources wr
            WHERE wr.workspace_id = w.id
        )
        AND NOT EXISTS (
            SELECT 1
            FROM workspace_notes n
            WHERE n.workspace_id = w.id
        )
    RETURNING w.id
),
grants AS (
    DELETE FROM workspace_session_grants
    WHERE workspace_id IN (
        SELECT id
        FROM deleted
    )
)
SELECT count(*)::bigint
FROM deleted;
