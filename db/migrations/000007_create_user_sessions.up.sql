CREATE TABLE user_sessions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    token_hash BYTEA NOT NULL,
    auth_method TEXT NOT NULL DEFAULT 'legacy',
    user_agent TEXT NOT NULL DEFAULT '',
    session_mode TEXT NOT NULL DEFAULT 'legacy',
    idle_timeout_seconds INTEGER NOT NULL DEFAULT 86400,
    authenticated_at TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL,
    idle_expires_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    revoke_reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX user_sessions_token_hash_idx ON user_sessions(token_hash);
CREATE INDEX user_sessions_user_id_idx ON user_sessions(user_id);
