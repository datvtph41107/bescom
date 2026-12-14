-- name: GetOwnAccountExport :one
WITH authorized_account AS (
    SELECT u.id, u.email, u.username, u.display_name, u.created_at,
        u.email_verified_at, (u.password_hash IS NOT NULL) AS password_configured
    FROM user_sessions current_session
    JOIN users u ON u.id = current_session.user_id
    WHERE current_session.id = sqlc.arg(session_id)::bigint
        AND current_session.revoked_at IS NULL
        AND current_session.expires_at > statement_timestamp()
        AND current_session.idle_expires_at > statement_timestamp()
        AND u.email_verified_at IS NOT NULL
        AND current_session.authenticated_at > statement_timestamp() - interval '5 minutes'
)
SELECT jsonb_build_object(
    'account', jsonb_build_object(
        'id', u.id::text,
        'email', u.email,
        'username', COALESCE(u.username, ''),
        'displayName', u.display_name,
        'createdAt', u.created_at,
        'emailVerifiedAt', u.email_verified_at,
        'passwordConfigured', u.password_configured
    ),
    'profile', COALESCE(
        (
            SELECT jsonb_build_object(
                'occupation', p.occupation,
                'completedAt', p.completed_at,
                'isPublic', p.is_public,
                'bio', p.bio,
                'website', p.website,
                'twitterUsername', p.twitter_username,
                'githubUsername', p.github_username
            )
            FROM user_profiles p
            WHERE p.user_id = u.id
        ),
        'null'::jsonb
    ),
    'notificationPreferences', COALESCE(
        (
            SELECT jsonb_agg(
                jsonb_build_object(
                    'topic', n.topic,
                    'channel', n.channel,
                    'enabled', n.enabled
                ) ORDER BY n.topic,
                n.channel
            )
            FROM user_notification_preferences n
            WHERE n.user_id = u.id
        ),
        '[]'::jsonb
    ),
    'signInMethods', COALESCE(
        (
            SELECT jsonb_agg(jsonb_build_object('provider', o.provider, 'connectedAt', o.created_at))
            FROM user_oauth_accounts o
            WHERE o.user_id = u.id
        ),
        '[]'::jsonb
    ),
    'sessions', COALESCE(
        (
            SELECT jsonb_agg(
                jsonb_build_object(
                    'id', s.id::text,
                    'method', s.auth_method,
                    'createdAt', s.created_at,
                    'lastSeenAt', s.last_seen_at,
                    'idleExpiresAt', s.idle_expires_at,
                    'expiresAt', s.expires_at,
                    'revokedAt', s.revoked_at,
                    'userAgent', s.user_agent
                ) ORDER BY s.created_at DESC
            )
            FROM user_sessions s
            WHERE s.user_id = u.id
        ),
        '[]'::jsonb
    ),
    'teams', COALESCE(
        (
            SELECT jsonb_agg(
                jsonb_build_object(
                    'id', t.id::text,
                    'name', t.name,
                    'role', CASE
                        WHEN t.owner_user_id = u.id THEN 'owner'
                        ELSE tm.role
                    END
                ) ORDER BY t.id
            )
            FROM teams t
            LEFT JOIN team_members tm ON tm.team_id = t.id
                AND tm.user_id = u.id
            WHERE t.owner_user_id = u.id
                OR tm.user_id IS NOT NULL
        ),
        '[]'::jsonb
    ),
    'workspaces', COALESCE(
        (
            SELECT jsonb_agg(
                jsonb_build_object(
                    'id', w.id::text,
                    'name', w.name,
                    'kind', w.kind,
                    'tagline', w.tagline,
                    'logoColor', w.logo_color,
                    'ownerTeamID', w.owner_team_id::text,
                    'role', CASE
                        WHEN w.owner_user_id = u.id OR t.owner_user_id = u.id THEN 'owner'
                        ELSE tm.role
                    END
                ) ORDER BY w.id
            )
            FROM workspaces w
            LEFT JOIN teams t ON t.id = w.owner_team_id
            LEFT JOIN team_members tm ON tm.team_id = t.id
                AND tm.user_id = u.id
            WHERE (
                w.kind = 'personal'
                AND w.owner_user_id = u.id
            )
                OR (
                    w.kind = 'team'
                    AND (
                        t.owner_user_id = u.id
                        OR tm.role IN ('admin', 'member')
                    )
                )
        ),
        '[]'::jsonb
    ),
    'exportedAt', statement_timestamp()
)::jsonb AS data
FROM authorized_account u;
