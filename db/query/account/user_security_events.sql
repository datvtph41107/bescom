-- name: GetOwnSecurityHistory :one
SELECT COALESCE(
    jsonb_agg(
        jsonb_build_object(
            'event', e.event,
            'occurredAt', e.occurred_at
        ) ORDER BY e.occurred_at DESC,
        e.id DESC
    ),
    '[]'::jsonb
)::jsonb AS data
FROM (
    SELECT id, event, occurred_at
    FROM user_security_events
    WHERE user_id = sqlc.arg(user_id)::bigint
        AND occurred_at >= statement_timestamp() - interval '30 days'
    ORDER BY occurred_at DESC, id DESC
    LIMIT 100
) e;

-- name: RecordSecurityEvent :exec
-- Application callers supply fixed event names, never request data.
INSERT INTO user_security_events (user_id, event)
VALUES (sqlc.arg(user_id)::bigint, sqlc.arg(event)::text);

-- name: PurgeSecurityEvents :execrows
DELETE FROM user_security_events
WHERE id IN (
    SELECT id
    FROM user_security_events
    WHERE occurred_at < statement_timestamp() - interval '30 days'
    ORDER BY occurred_at
    LIMIT 500
    FOR UPDATE SKIP LOCKED
);
