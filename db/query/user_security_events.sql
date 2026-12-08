-- name: GetOwnSecurityHistory :one
SELECT COALESCE(jsonb_agg(jsonb_build_object('event',e.event,'occurredAt',e.occurred_at) ORDER BY e.occurred_at DESC,e.id DESC),'[]'::jsonb)::jsonb AS data
FROM (SELECT id,event,occurred_at FROM user_security_events WHERE user_id=sqlc.arg(user_id)::bigint AND occurred_at>=statement_timestamp()-interval '30 days' ORDER BY occurred_at DESC,id DESC LIMIT 100) e;

-- name: GetOwnAccountExport :one
SELECT jsonb_build_object(
  'account',jsonb_build_object('id',u.id::text,'email',u.email,'username',COALESCE(u.username,''),'displayName',u.display_name,'createdAt',u.created_at,'emailVerifiedAt',u.email_verified_at,'passwordConfigured',u.password_hash IS NOT NULL),
  'profile',COALESCE((SELECT jsonb_build_object('occupation',p.occupation,'completedAt',p.completed_at,'isPublic',p.is_public,'bio',p.bio,'website',p.website,'twitterUsername',p.twitter_username,'githubUsername',p.github_username) FROM user_profiles p WHERE p.user_id=u.id),'null'::jsonb),
  'notificationPreferences',COALESCE((SELECT jsonb_agg(jsonb_build_object('topic',n.topic,'channel',n.channel,'enabled',n.enabled) ORDER BY n.topic,n.channel) FROM user_notification_preferences n WHERE n.user_id=u.id),'[]'::jsonb),
  'signInMethods',COALESCE((SELECT jsonb_agg(jsonb_build_object('provider',o.provider,'connectedAt',o.created_at)) FROM user_oauth_accounts o WHERE o.user_id=u.id),'[]'::jsonb),
  'sessions',COALESCE((SELECT jsonb_agg(jsonb_build_object('id',s.id::text,'method',s.auth_method,'createdAt',s.created_at,'lastSeenAt',s.last_seen_at,'idleExpiresAt',s.idle_expires_at,'expiresAt',s.expires_at,'revokedAt',s.revoked_at,'userAgent',s.user_agent) ORDER BY s.created_at DESC) FROM user_sessions s WHERE s.user_id=u.id),'[]'::jsonb),
  'teams',COALESCE((SELECT jsonb_agg(jsonb_build_object('id',t.id::text,'name',t.name,'role',CASE WHEN t.owner_user_id=u.id THEN 'owner' ELSE tm.role END) ORDER BY t.id) FROM teams t LEFT JOIN team_members tm ON tm.team_id=t.id AND tm.user_id=u.id WHERE t.owner_user_id=u.id OR tm.user_id IS NOT NULL),'[]'::jsonb),
  'workspaces',COALESCE((SELECT jsonb_agg(jsonb_build_object('id',w.id::text,'name',w.name,'kind',w.kind,'tagline',w.tagline,'logoColor',w.logo_color,'ownerTeamID',w.owner_team_id::text,'role',CASE WHEN w.owner_user_id=u.id OR t.owner_user_id=u.id THEN 'owner' WHEN w.owner_team_id IS NOT NULL THEN tm.role ELSE m.role END) ORDER BY w.id)
    FROM workspaces w LEFT JOIN teams t ON t.id=w.owner_team_id
    LEFT JOIN team_members tm ON tm.team_id=t.id AND tm.user_id=u.id
    LEFT JOIN workspace_members m ON m.workspace_id=w.id AND w.owner_team_id IS NULL AND m.user_id=u.id
    WHERE w.owner_user_id=u.id OR t.owner_user_id=u.id OR (w.kind='team' AND ((w.owner_team_id IS NOT NULL AND tm.role IN ('admin','member')) OR (w.owner_team_id IS NULL AND m.role IN ('editor','viewer'))))),'[]'::jsonb),
  'exportedAt',statement_timestamp()
)::jsonb AS data
FROM user_sessions current_session JOIN users u ON u.id=current_session.user_id
WHERE current_session.id=sqlc.arg(session_id)::bigint
AND current_session.revoked_at IS NULL
  AND current_session.expires_at > statement_timestamp()
  AND current_session.idle_expires_at > statement_timestamp()
  AND u.email_verified_at IS NOT NULL
AND current_session.authenticated_at>statement_timestamp()-interval '5 minutes';

-- name: RecordSecurityEvent :exec
-- Application callers supply fixed event names, never request data.
INSERT INTO user_security_events (user_id, event) VALUES (sqlc.arg(user_id)::bigint, sqlc.arg(event)::text);
