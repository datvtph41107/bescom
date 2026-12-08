-- name: CreateTeam :one
INSERT INTO teams (owner_user_id, name, tagline, logo_color)
VALUES (sqlc.arg(user_id)::bigint, sqlc.arg(name)::text, sqlc.arg(tagline)::text, sqlc.arg(logo_color)::text)
RETURNING id;

-- name: ListUserTeams :many
SELECT jsonb_build_object(
    'id', t.id::text, 'name', t.name, 'tagline', t.tagline,
    'logoColor', t.logo_color, 'ownerID', t.owner_user_id::text,
    'role', CASE WHEN t.owner_user_id = sqlc.arg(user_id)::bigint THEN 'owner' ELSE m.role END
)::jsonb AS data
FROM teams t
LEFT JOIN team_members m ON m.team_id = t.id AND m.user_id = sqlc.arg(user_id)::bigint
WHERE t.owner_user_id = sqlc.arg(user_id)::bigint OR m.user_id IS NOT NULL
ORDER BY t.id;

-- name: GetUserTeam :one
SELECT jsonb_build_object(
    'id', t.id::text, 'name', t.name, 'tagline', t.tagline,
    'logoColor', t.logo_color, 'ownerID', t.owner_user_id::text,
    'role', CASE WHEN t.owner_user_id = sqlc.arg(user_id)::bigint THEN 'owner' ELSE m.role END
)::jsonb AS data
FROM teams t
LEFT JOIN team_members m ON m.team_id = t.id AND m.user_id = sqlc.arg(user_id)::bigint
WHERE t.id = sqlc.arg(team_id)::bigint
  AND (t.owner_user_id = sqlc.arg(user_id)::bigint OR m.user_id IS NOT NULL);

-- name: LockOwnedTeam :one
SELECT id FROM teams WHERE id = sqlc.arg(team_id)::bigint
  AND owner_user_id = sqlc.arg(user_id)::bigint FOR UPDATE;

-- name: CreateTeamWorkspace :one
-- Caller locks the owned team row in the same transaction.
INSERT INTO workspaces (owner_team_id, kind, name, logo_color)
SELECT t.id, 'team', sqlc.arg(name)::text, sqlc.arg(logo_color)::text
FROM teams t WHERE t.id = sqlc.arg(team_id)::bigint
  AND t.owner_user_id = sqlc.arg(user_id)::bigint
RETURNING id;

-- name: DeleteEmptyTeam :execrows
-- Caller locks the owned team row and verifies current password.
DELETE FROM teams t WHERE t.id = sqlc.arg(team_id)::bigint
  AND t.owner_user_id = sqlc.arg(user_id)::bigint AND t.name = sqlc.arg(name)::text
  AND NOT EXISTS (SELECT 1 FROM workspaces w WHERE w.owner_team_id = t.id)
  AND NOT EXISTS (SELECT 1 FROM team_members m WHERE m.team_id = t.id);

-- name: ListTeamWorkspaces :many
-- Canonical team membership supplies working access; editor is a temporary wire projection.
SELECT jsonb_build_object(
    'id', w.id::text, 'name', w.name, 'kind', w.kind,
    'tagline', w.tagline, 'logoColor', w.logo_color,
    'ownerTeamID', w.owner_team_id::text,
    'role', CASE WHEN t.owner_user_id = sqlc.arg(user_id)::bigint THEN 'owner' ELSE 'editor' END
)::jsonb AS data
FROM workspaces w
JOIN teams t ON t.id = w.owner_team_id
LEFT JOIN team_members m ON m.team_id = t.id AND m.user_id = sqlc.arg(user_id)::bigint
WHERE t.id = sqlc.arg(team_id)::bigint
  AND (t.owner_user_id = sqlc.arg(user_id)::bigint OR m.role IN ('admin', 'member'))
ORDER BY w.id;
