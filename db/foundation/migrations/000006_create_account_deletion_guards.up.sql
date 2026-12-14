CREATE TABLE account_deletion_guards (
    identity_hash bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (identity_hash)
);
CREATE INDEX account_deletion_guards_expires_at_idx ON account_deletion_guards (expires_at);
