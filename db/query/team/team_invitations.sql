-- name: PutTeamInvitation :one
-- Caller locks Team and recipient User before this operation.
-- No unique business index required: one Team lock serializes invite writes.
WITH eligible_recipient AS (
    SELECT t.id AS team_id, t.owner_user_id AS inviter_user_id, u.id AS user_id
    FROM teams t
    JOIN users u ON u.id = sqlc.arg(user_id)::bigint
    WHERE t.id = sqlc.arg(team_id)::bigint
        AND t.owner_user_id = sqlc.arg(inviter_user_id)::bigint
        AND u.email_verified_at IS NOT NULL
        AND u.id <> t.owner_user_id
        AND NOT EXISTS (
            SELECT 1
            FROM team_members m
            WHERE m.team_id = t.id
                AND m.user_id = u.id
        )
),
renewed_invitation AS (
    UPDATE team_invitations i
    SET
        inviter_user_id = e.inviter_user_id,
        role = sqlc.arg(role)::text,
        created_at = statement_timestamp(),
        expires_at = statement_timestamp() + interval '7 days'
    FROM eligible_recipient e
    WHERE i.id = (
        SELECT existing.id
        FROM team_invitations existing
        WHERE existing.team_id = e.team_id
            AND existing.user_id = e.user_id
    )
    RETURNING i.id
),
created_invitation AS (
    INSERT INTO team_invitations (team_id, inviter_user_id, user_id, role, expires_at)
    SELECT
        team_id,
        inviter_user_id,
        user_id,
        sqlc.arg(role)::text,
        statement_timestamp() + interval '7 days'
    FROM eligible_recipient
    WHERE NOT EXISTS (
        SELECT 1
        FROM renewed_invitation
    )
    RETURNING id
)
SELECT id
FROM renewed_invitation
UNION ALL
SELECT id
FROM created_invitation;

-- name: ListTeamInvitations :many
SELECT jsonb_build_object(
    'id', i.id::text,
    'userID', i.user_id::text,
    'username', COALESCE(u.username, ''),
    'displayName', u.display_name,
    'role', i.role,
    'expiresAt', i.expires_at
)::jsonb AS data
FROM team_invitations i
JOIN users u ON u.id = i.user_id
WHERE i.team_id = sqlc.arg(team_id)::bigint
    AND i.expires_at > statement_timestamp()
ORDER BY i.id;

-- name: ListOwnTeamInvitations :many
SELECT jsonb_build_object(
    'id', i.id::text,
    'teamID', t.id::text,
    'name', t.name,
    'role', i.role,
    'expiresAt', i.expires_at
)::jsonb AS data
FROM team_invitations i
JOIN teams t ON t.id = i.team_id
WHERE i.user_id = sqlc.arg(user_id)::bigint
    AND i.expires_at > statement_timestamp()
ORDER BY i.id;

-- name: GetInvitationTeam :one
SELECT team_id
FROM team_invitations
WHERE id = sqlc.arg(id)::bigint
    AND user_id = sqlc.arg(user_id)::bigint
    AND expires_at > statement_timestamp();

-- name: AcceptTeamInvitation :execrows
WITH eligible_invitation AS (
    SELECT i.team_id, i.user_id, i.role
    FROM team_invitations i
    JOIN teams t ON t.id = i.team_id
    JOIN users u ON u.id = i.user_id
    WHERE i.id = sqlc.arg(id)::bigint
        AND i.team_id = sqlc.arg(team_id)::bigint
        AND i.user_id = sqlc.arg(user_id)::bigint
        AND i.expires_at > statement_timestamp()
        AND u.email_verified_at IS NOT NULL
        AND t.owner_user_id <> i.user_id
        AND i.inviter_user_id = t.owner_user_id
        AND i.role IN ('admin', 'member')
)
INSERT INTO team_members (team_id, user_id, role)
SELECT team_id, user_id, role
FROM eligible_invitation
ON CONFLICT (team_id, user_id) DO NOTHING;

-- name: ConsumeTeamInvitation :execrows
DELETE FROM team_invitations
WHERE id = sqlc.arg(id)::bigint
    AND team_id = sqlc.arg(team_id)::bigint
    AND user_id = sqlc.arg(user_id)::bigint
    AND expires_at > statement_timestamp();

-- name: RevokeTeamInvitation :execrows
DELETE FROM team_invitations
WHERE id = sqlc.arg(id)::bigint
    AND team_id = sqlc.arg(team_id)::bigint;

-- name: RevokeAllTeamInvitations :exec
DELETE FROM team_invitations
WHERE team_id = sqlc.arg(team_id)::bigint;

-- name: DeleteTeamInvitationsForUser :exec
DELETE FROM team_invitations
WHERE user_id = sqlc.arg(user_id)::bigint
    OR inviter_user_id = sqlc.arg(user_id)::bigint;

-- name: PurgeTeamInvitations :execrows
DELETE FROM team_invitations
WHERE id IN (
    SELECT id
    FROM team_invitations
    WHERE expires_at <= statement_timestamp()
    ORDER BY expires_at
    LIMIT 500
    FOR UPDATE SKIP LOCKED
);
