CREATE TABLE user_password_reset_requests (
    user_id BIGINT PRIMARY KEY,
    token_hash BYTEA NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL
);
