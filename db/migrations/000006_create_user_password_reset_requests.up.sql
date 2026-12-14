CREATE TABLE user_password_reset_requests (
    user_id BIGINT PRIMARY KEY,
    token_hash BYTEA NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX user_password_reset_requests_token_hash_idx ON user_password_reset_requests(token_hash);
