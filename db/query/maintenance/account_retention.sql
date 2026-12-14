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

-- name: PurgeAccountDeletionGuards :execrows
DELETE FROM account_deletion_guards
WHERE identity_hash IN (
    SELECT identity_hash
    FROM account_deletion_guards
    WHERE expires_at <= statement_timestamp()
    ORDER BY expires_at
    LIMIT 500
    FOR UPDATE SKIP LOCKED
);
