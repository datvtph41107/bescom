-- name: PutAccountDeletionGuard :exec
INSERT INTO account_deletion_guards (identity_hash, expires_at)
VALUES (sqlc.arg(identity_hash)::bytea, statement_timestamp() + interval '10 minutes')
ON CONFLICT (identity_hash) DO UPDATE
SET
    expires_at = EXCLUDED.expires_at;

-- name: AccountDeletionGuardActive :one
SELECT EXISTS (
    SELECT 1
    FROM account_deletion_guards
    WHERE identity_hash = sqlc.arg(identity_hash)::bytea
        AND expires_at > statement_timestamp()
) AS active;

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
