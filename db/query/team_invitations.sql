-- name: PutTeamInvitation :one
INSERT INTO team_invitations(team_id,inviter_user_id,user_id,role,expires_at)
SELECT t.id,t.owner_user_id,u.id,sqlc.arg(role)::text,statement_timestamp()+interval '7 days'
FROM teams t JOIN users u ON u.id=sqlc.arg(user_id)::bigint
WHERE t.id=sqlc.arg(team_id)::bigint AND t.owner_user_id=sqlc.arg(inviter_user_id)::bigint
AND u.email_verified_at IS NOT NULL AND u.id<>t.owner_user_id
AND NOT EXISTS(SELECT 1 FROM team_members m WHERE m.team_id=t.id AND m.user_id=u.id)
ON CONFLICT(team_id,user_id) DO UPDATE SET inviter_user_id=EXCLUDED.inviter_user_id,
role=EXCLUDED.role,created_at=statement_timestamp(),expires_at=EXCLUDED.expires_at
RETURNING id;

-- name: ListTeamInvitations :many
SELECT jsonb_build_object('id',i.id::text,'userID',i.user_id::text,'username',COALESCE(u.username,''),'displayName',u.display_name,'role',i.role,'expiresAt',i.expires_at)::jsonb AS data
FROM team_invitations i JOIN users u ON u.id=i.user_id
WHERE i.team_id=sqlc.arg(team_id)::bigint AND i.expires_at>statement_timestamp()
ORDER BY i.id;

-- name: ListOwnTeamInvitations :many
SELECT jsonb_build_object('id',i.id::text,'teamID',t.id::text,'name',t.name,'role',i.role,'expiresAt',i.expires_at)::jsonb AS data
FROM team_invitations i JOIN teams t ON t.id=i.team_id
WHERE i.user_id=sqlc.arg(user_id)::bigint AND i.expires_at>statement_timestamp()
ORDER BY i.id;

-- name: GetInvitationTeam :one
SELECT team_id FROM team_invitations WHERE id=sqlc.arg(id)::bigint AND user_id=sqlc.arg(user_id)::bigint
AND expires_at>statement_timestamp();

-- name: AcceptTeamInvitation :execrows
INSERT INTO team_members(team_id,user_id,role)
SELECT i.team_id,i.user_id,i.role FROM team_invitations i JOIN teams t ON t.id=i.team_id
JOIN users u ON u.id=i.user_id
WHERE i.id=sqlc.arg(id)::bigint AND i.team_id=sqlc.arg(team_id)::bigint
AND i.user_id=sqlc.arg(user_id)::bigint AND i.expires_at>statement_timestamp()
AND u.email_verified_at IS NOT NULL AND t.owner_user_id<>i.user_id
ON CONFLICT(team_id,user_id) DO NOTHING;

-- name: ConsumeTeamInvitation :execrows
DELETE FROM team_invitations WHERE id=sqlc.arg(id)::bigint AND team_id=sqlc.arg(team_id)::bigint
AND user_id=sqlc.arg(user_id)::bigint AND expires_at>statement_timestamp();

-- name: RevokeTeamInvitation :execrows
DELETE FROM team_invitations WHERE id=sqlc.arg(id)::bigint AND team_id=sqlc.arg(team_id)::bigint;

-- name: RevokeAllTeamInvitations :exec
DELETE FROM team_invitations WHERE team_id=sqlc.arg(team_id)::bigint;
