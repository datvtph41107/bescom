-- name: LockTeam :one
SELECT id
FROM teams
WHERE id = sqlc.arg(team_id)::bigint
FOR UPDATE;

-- name: GetTeamRole :one
SELECT (
    CASE
        WHEN t.owner_user_id = sqlc.arg(user_id)::bigint THEN 'owner'
        ELSE COALESCE(m.role, '')
    END
)::text AS role
FROM teams t
LEFT JOIN team_members m ON m.team_id = t.id
    AND m.user_id = sqlc.arg(user_id)::bigint
WHERE t.id = sqlc.arg(team_id)::bigint;

-- name: ListTeamMembers :many
SELECT jsonb_build_object(
    'userID', u.id::text,
    'username', COALESCE(u.username, ''),
    'displayName', u.display_name,
    'role', x.role
)::jsonb AS data
FROM (
    SELECT owner_user_id AS user_id, 'owner'::text AS role
    FROM teams
    WHERE id = sqlc.arg(team_id)::bigint
    UNION ALL SELECT m.user_id, m.role
    FROM team_members m
    JOIN teams t ON t.id = m.team_id
    WHERE m.team_id = sqlc.arg(team_id)::bigint
        AND m.user_id <> t.owner_user_id
) x
JOIN users u ON u.id = x.user_id
ORDER BY x.role, u.id;

-- name: RemoveTeamMember :execrows
DELETE FROM team_members
WHERE team_id = sqlc.arg(team_id)::bigint
    AND user_id = sqlc.arg(user_id)::bigint;

-- name: ChangeTeamMemberRole :execrows
UPDATE team_members
SET
    role = sqlc.arg(role)::text
WHERE team_id = sqlc.arg(team_id)::bigint
    AND user_id = sqlc.arg(user_id)::bigint;

-- name: AddFormerTeamOwner :execrows
INSERT INTO team_members (team_id, user_id, role)
VALUES (sqlc.arg(team_id)::bigint, sqlc.arg(user_id)::bigint, 'member');

-- name: HasTeamResponsibilities :one
SELECT EXISTS (
    SELECT 1 FROM teams WHERE owner_user_id = sqlc.arg(user_id)::bigint
    UNION ALL
    SELECT 1 FROM team_members WHERE user_id = sqlc.arg(user_id)::bigint
) AS has_responsibilities;
