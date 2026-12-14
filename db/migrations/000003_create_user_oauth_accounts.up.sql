CREATE TABLE user_oauth_accounts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    provider TEXT NOT NULL,
    provider_user_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX user_oauth_accounts_provider_subject_idx ON user_oauth_accounts(provider,provider_user_id);
CREATE INDEX user_oauth_accounts_user_provider_idx ON user_oauth_accounts(user_id,provider);
