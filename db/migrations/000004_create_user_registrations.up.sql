CREATE TABLE user_registrations (
    email TEXT PRIMARY KEY,
    verified_user_id BIGINT,
    display_name TEXT NOT NULL,
    username TEXT,
    password_hash TEXT NOT NULL,
    browser_hash BYTEA NOT NULL,
    code_mac BYTEA NOT NULL,
    link_hash BYTEA,
    attempts INTEGER NOT NULL DEFAULT 0,
    sent_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX user_registrations_link_hash_idx ON user_registrations(link_hash);
CREATE INDEX user_registrations_expires_at_idx ON user_registrations(expires_at);
