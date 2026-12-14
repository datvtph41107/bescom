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
