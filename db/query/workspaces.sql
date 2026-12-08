-- name: CreateWorkspace :one
-- Caller holds the owner identity lock.
INSERT INTO workspaces (owner_user_id, kind, name, logo_color)
VALUES (sqlc.arg(user_id)::bigint, sqlc.arg(kind)::text, sqlc.arg(name)::text,
        COALESCE(NULLIF(sqlc.arg(logo_color)::text, ''), 'pink'))
RETURNING id;

-- name: ListUserWorkspaces :many
-- Canonical Team-owned workspaces derive participation from team_members.
-- Legacy User-owned shared workspaces remain transitional.
SELECT jsonb_build_object(
    'id', accessible.id::text, 'name', accessible.name, 'kind', accessible.kind,
    'tagline', accessible.tagline, 'logoColor', accessible.logo_color, 'role', accessible.role,
    'ownerTeamID', accessible.owner_team_id::text
)::jsonb AS data
FROM (
    SELECT w.id, w.name, w.kind, w.tagline, w.logo_color, w.owner_team_id, 'owner'::text AS role
    FROM workspaces w
    WHERE w.owner_user_id = sqlc.arg(user_id)::bigint
      AND w.kind IN ('personal', 'team')
    UNION ALL
    SELECT w.id, w.name, w.kind, w.tagline, w.logo_color, w.owner_team_id, 'owner'::text AS role
    FROM teams t JOIN workspaces w ON w.owner_team_id = t.id
    WHERE t.owner_user_id = sqlc.arg(user_id)::bigint
      AND w.kind = 'team'
    UNION ALL
    SELECT w.id, w.name, w.kind, w.tagline, w.logo_color, w.owner_team_id, m.role
    FROM workspace_members m
    JOIN workspaces w ON w.id = m.workspace_id AND w.owner_team_id IS NULL
    WHERE m.user_id = sqlc.arg(user_id)::bigint
      AND COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id)) <> sqlc.arg(user_id)::bigint
      AND w.kind = 'team'
      AND m.role IN ('editor', 'viewer')
    UNION ALL
    SELECT w.id, w.name, w.kind, w.tagline, w.logo_color, w.owner_team_id, 'editor'::text AS role
    FROM team_members m JOIN teams t ON t.id = m.team_id
    JOIN workspaces w ON w.owner_team_id = t.id
    WHERE m.user_id = sqlc.arg(user_id)::bigint AND t.owner_user_id <> m.user_id
      AND m.role IN ('admin','member') AND w.kind = 'team'
) accessible
ORDER BY accessible.id;

-- name: LockWorkspace :one
SELECT id FROM workspaces WHERE id=sqlc.arg(id)::bigint FOR UPDATE;

-- name: GetWorkspaceRole :one
SELECT (CASE WHEN COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id))=sqlc.arg(user_id)::bigint THEN 'owner' WHEN w.kind = 'team' AND w.owner_team_id IS NOT NULL AND tm.role IN ('admin','member') THEN 'editor' WHEN w.kind = 'team' AND w.owner_team_id IS NULL AND m.role IN ('editor', 'viewer') THEN m.role ELSE '' END)::text AS role
FROM workspaces w LEFT JOIN workspace_members m ON m.workspace_id=w.id AND w.owner_team_id IS NULL AND m.user_id=sqlc.arg(user_id)::bigint
LEFT JOIN team_members tm ON tm.team_id=w.owner_team_id AND tm.user_id=sqlc.arg(user_id)::bigint WHERE w.id=sqlc.arg(workspace_id)::bigint;

-- name: GetWorkspaceKind :one
SELECT kind FROM workspaces WHERE id=sqlc.arg(id)::bigint;

-- name: GetWorkspaceView :one
SELECT (jsonb_build_object('id',w.id::text,'name',w.name,'kind',w.kind,'tagline',w.tagline,'logoColor',w.logo_color,'ownerID',COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id))::text,'ownerTeamID',w.owner_team_id::text) )::jsonb AS data FROM workspaces w WHERE w.id=sqlc.arg(id)::bigint;

-- name: ListWorkspaceMembers :many
SELECT (jsonb_build_object('userID',u.id::text,'username',COALESCE(u.username,''),'displayName',u.display_name,'role',x.role) )::jsonb AS data
FROM (
    SELECT COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id)) AS user_id, 'owner'::text AS role
    FROM workspaces w WHERE w.id = sqlc.arg(workspace_id)::bigint
    UNION ALL
    SELECT m.user_id, m.role
    FROM workspace_members m JOIN workspaces w ON w.id = m.workspace_id AND w.owner_team_id IS NULL
    WHERE m.workspace_id = sqlc.arg(workspace_id)::bigint
      AND w.kind = 'team'
      AND m.user_id <> COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id))
      AND m.role IN ('editor', 'viewer')
    UNION ALL
    SELECT m.user_id, 'editor'::text AS role
    FROM team_members m JOIN teams t ON t.id = m.team_id JOIN workspaces w ON w.owner_team_id = t.id
    WHERE w.id = sqlc.arg(workspace_id)::bigint AND w.kind = 'team'
      AND m.user_id <> t.owner_user_id AND m.role IN ('admin','member')
) x JOIN users u ON u.id = x.user_id
ORDER BY x.role, u.id;

-- name: RenameWorkspace :execrows
UPDATE workspaces SET name=sqlc.arg(name)::text WHERE id=sqlc.arg(id)::bigint;

-- name: PutWorkspaceInvitation :one
-- Caller holds the workspace row lock. Lock the invitee against account deletion.
WITH invitee AS (
    SELECT u.id FROM users u
    JOIN workspaces w ON w.id = sqlc.arg(workspace_id)::bigint
    WHERE u.id = sqlc.arg(user_id)::bigint AND u.email_verified_at IS NOT NULL
      AND w.kind = 'team' AND w.owner_team_id IS NULL AND COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id)) <> u.id
      AND sqlc.arg(role)::text IN ('editor', 'viewer')
      AND NOT EXISTS (SELECT 1 FROM workspace_members m WHERE m.workspace_id = w.id AND m.user_id = u.id)
    FOR UPDATE OF u
), updated AS (
    UPDATE workspace_invitations SET role = sqlc.arg(role)::text,
        expires_at = statement_timestamp() + interval '7 days'
    WHERE workspace_id = sqlc.arg(workspace_id)::bigint
      AND user_id IN (SELECT id FROM invitee)
    RETURNING id
), created AS (
    INSERT INTO workspace_invitations (workspace_id, user_id, role, expires_at)
    SELECT sqlc.arg(workspace_id)::bigint, invitee.id, sqlc.arg(role)::text,
        statement_timestamp() + interval '7 days'
    FROM invitee WHERE NOT EXISTS (SELECT 1 FROM updated)
    RETURNING id
)
SELECT count(*)::bigint AS affected FROM (
    SELECT id FROM updated UNION ALL SELECT id FROM created
) rows_changed;

-- name: ListWorkspaceInvitations :many
SELECT (jsonb_build_object('id',i.id::text,'username',COALESCE(u.username,''),'displayName',u.display_name,'role',i.role,'expiresAt',i.expires_at) )::jsonb AS data
FROM workspace_invitations i JOIN users u ON u.id=i.user_id JOIN workspaces w ON w.id=i.workspace_id
WHERE i.workspace_id=sqlc.arg(workspace_id)::bigint AND i.expires_at > statement_timestamp()
  AND w.kind = 'team' AND w.owner_team_id IS NULL AND COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id)) <> i.user_id
  AND i.role IN ('editor', 'viewer') AND u.email_verified_at IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM workspace_members m WHERE m.workspace_id = w.id AND m.user_id = i.user_id)
ORDER BY i.id;

-- name: ListMyInvitations :many
SELECT (jsonb_build_object('id',i.id::text,'workspaceID',w.id::text,'name',w.name,'role',i.role,'expiresAt',i.expires_at) )::jsonb AS data
FROM workspace_invitations i JOIN workspaces w ON w.id=i.workspace_id JOIN users u ON u.id=i.user_id
WHERE i.user_id=sqlc.arg(user_id)::bigint AND i.expires_at > statement_timestamp()
  AND w.kind = 'team' AND w.owner_team_id IS NULL AND COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id)) <> i.user_id
  AND i.role IN ('editor', 'viewer') AND u.email_verified_at IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM workspace_members m WHERE m.workspace_id = w.id AND m.user_id = i.user_id)
ORDER BY i.id;

-- name: GetInvitationWorkspace :one
SELECT i.workspace_id FROM workspace_invitations i JOIN workspaces w ON w.id=i.workspace_id JOIN users u ON u.id=i.user_id
WHERE i.id=sqlc.arg(id)::bigint AND i.user_id=sqlc.arg(user_id)::bigint AND i.expires_at > statement_timestamp()
  AND w.kind = 'team' AND w.owner_team_id IS NULL AND COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id)) <> i.user_id
  AND i.role IN ('editor', 'viewer') AND u.email_verified_at IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM workspace_members m WHERE m.workspace_id = w.id AND m.user_id = i.user_id);

-- name: AcceptWorkspaceInvitation :execrows
WITH changed AS (
    INSERT INTO workspace_members(workspace_id,user_id,role)
SELECT i.workspace_id,i.user_id,i.role FROM workspace_invitations i JOIN workspaces w ON w.id=i.workspace_id
WHERE i.id=sqlc.arg(id)::bigint AND i.workspace_id=sqlc.arg(workspace_id)::bigint AND i.user_id=sqlc.arg(user_id)::bigint AND i.expires_at>statement_timestamp() AND w.kind='team' AND w.owner_team_id IS NULL AND COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id))<>sqlc.arg(user_id)::bigint
AND i.role IN ('editor', 'viewer')
ON CONFLICT(workspace_id,user_id) DO NOTHING
    RETURNING user_id
)
INSERT INTO user_security_events (user_id, event)
SELECT user_id, 'workspace.membership_added' FROM changed;

-- name: RemoveMyInvitation :execrows
DELETE FROM workspace_invitations WHERE id=sqlc.arg(id)::bigint AND user_id=sqlc.arg(user_id)::bigint
AND expires_at > statement_timestamp();

-- name: RevokeWorkspaceInvitation :execrows
DELETE FROM workspace_invitations WHERE id=sqlc.arg(id)::bigint AND workspace_id=sqlc.arg(workspace_id)::bigint;

-- name: ChangeWorkspaceMemberRole :execrows
WITH prior AS (
    SELECT workspace_id, user_id, role FROM workspace_members
    WHERE workspace_id = sqlc.arg(workspace_id)::bigint AND user_id = sqlc.arg(user_id)::bigint
    FOR UPDATE
), recorded AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT user_id, 'workspace.role_changed' FROM prior
    WHERE role IS DISTINCT FROM sqlc.arg(role)::text
)
UPDATE workspace_members m SET role = sqlc.arg(role)::text
FROM prior p WHERE m.workspace_id = p.workspace_id AND m.user_id = p.user_id;

-- name: RemoveWorkspaceMember :execrows
WITH changed AS (
    DELETE FROM workspace_members WHERE workspace_id=sqlc.arg(workspace_id)::bigint AND user_id=sqlc.arg(user_id)::bigint
    RETURNING user_id
)
INSERT INTO user_security_events (user_id, event)
SELECT user_id, 'workspace.membership_removed' FROM changed;

-- name: AddWorkspaceMember :execrows
WITH changed AS (
    INSERT INTO workspace_members(workspace_id,user_id,role) VALUES(sqlc.arg(workspace_id)::bigint,sqlc.arg(user_id)::bigint,sqlc.arg(role)::text)
    RETURNING user_id
)
INSERT INTO user_security_events (user_id, event)
SELECT user_id, 'workspace.membership_added' FROM changed;

-- name: TransferWorkspaceOwner :execrows
WITH prior AS (
    SELECT id, owner_user_id FROM workspaces
    WHERE id = sqlc.arg(id)::bigint AND kind = 'team' AND owner_team_id IS NULL FOR UPDATE
), recorded AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT owner_user_id, 'workspace.owner_changed' FROM prior
    WHERE owner_user_id <> sqlc.arg(target_id)::bigint
    UNION ALL
    SELECT sqlc.arg(target_id)::bigint, 'workspace.owner_changed' FROM prior
    WHERE owner_user_id <> sqlc.arg(target_id)::bigint
)
UPDATE workspaces w SET owner_user_id = sqlc.arg(target_id)::bigint
FROM prior p WHERE w.id = p.id;

-- name: CountWorkspaceMembers :one
SELECT count(*) FROM workspace_members WHERE workspace_id=sqlc.arg(workspace_id)::bigint;

-- name: DeleteWorkspace :one
WITH deleted AS (
    DELETE FROM workspaces WHERE id=sqlc.arg(id)::bigint
    RETURNING id
), members AS (
    DELETE FROM workspace_members WHERE workspace_id IN (SELECT id FROM deleted)
    RETURNING user_id
), recorded AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT user_id, 'workspace.membership_removed' FROM members
), invitations AS (
    DELETE FROM workspace_invitations WHERE workspace_id IN (SELECT id FROM deleted)
), grants AS (
    DELETE FROM workspace_session_grants WHERE workspace_id IN (SELECT id FROM deleted)
)
SELECT count(*)::bigint AS affected FROM deleted;

-- name: CountTeamResponsibilities :one
SELECT (
    (SELECT count(*) FROM teams t WHERE t.owner_user_id = sqlc.arg(user_id)::bigint)
    + (SELECT count(*) FROM team_members m WHERE m.user_id = sqlc.arg(user_id)::bigint)
    + (SELECT count(*) FROM workspaces w WHERE w.kind = 'team'
       AND (w.owner_user_id = sqlc.arg(user_id)::bigint OR EXISTS (
           SELECT 1 FROM workspace_members m WHERE m.workspace_id = w.id AND m.user_id = sqlc.arg(user_id)::bigint
       )))
)::bigint AS count;


-- name: UpdateTeamProfile :execrows
UPDATE workspaces SET name=sqlc.arg(name)::text, tagline=sqlc.arg(tagline)::text, logo_color=sqlc.arg(logo_color)::text WHERE id=sqlc.arg(id)::bigint AND kind='team';

-- name: DeleteConfirmedEmptyTeam :one
WITH deleted AS (
    DELETE FROM workspaces w WHERE w.id=sqlc.arg(id)::bigint AND w.kind='team' AND w.owner_team_id IS NULL AND w.name=sqlc.arg(name)::text AND COALESCE(w.owner_user_id, (SELECT t.owner_user_id FROM teams t WHERE t.id = w.owner_team_id))=sqlc.arg(owner_user_id)::bigint
AND NOT EXISTS (SELECT 1 FROM workspace_members m WHERE m.workspace_id=w.id)
    RETURNING id
), members AS (
    DELETE FROM workspace_members WHERE workspace_id IN (SELECT id FROM deleted)
    RETURNING user_id
), recorded AS (
    INSERT INTO user_security_events (user_id, event)
    SELECT user_id, 'workspace.membership_removed' FROM members
), invitations AS (
    DELETE FROM workspace_invitations WHERE workspace_id IN (SELECT id FROM deleted)
), grants AS (
    DELETE FROM workspace_session_grants WHERE workspace_id IN (SELECT id FROM deleted)
)
SELECT count(*)::bigint AS affected FROM deleted;

-- name: IsTeamOwnedWorkspace :one
SELECT (owner_team_id IS NOT NULL) AS team_owned FROM workspaces WHERE id = $1;

-- name: GetWorkspaceTeamID :one
SELECT COALESCE(owner_team_id,0)::bigint FROM workspaces WHERE id=sqlc.arg(id)::bigint;
