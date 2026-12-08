-- Restore empty historical schema only. Previously removed proofs cannot be recovered.
BEGIN;
ALTER TABLE sessions ADD COLUMN second_factor TEXT NOT NULL DEFAULT 'unknown';
CREATE TABLE pending_totp_enrollments (
    session_id BIGINT PRIMARY KEY,
    generation BYTEA NOT NULL,
    secret_envelope BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE user_totp_credentials (
    user_id BIGINT PRIMARY KEY,
    generation BYTEA NOT NULL,
    secret_envelope BYTEA NOT NULL,
    last_used_step BIGINT NOT NULL,
    enabled_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp()
);
CREATE TABLE totp_recovery_codes (
    generation BYTEA NOT NULL,
    code_hash BYTEA NOT NULL,
    PRIMARY KEY (generation, code_hash)
);
CREATE TABLE mfa_login_proofs (
    token_hash BYTEA PRIMARY KEY,
    generation BYTEA NOT NULL,
    browser_hash BYTEA NOT NULL,
    primary_method TEXT NOT NULL,
    google_subject TEXT NOT NULL DEFAULT '',
    stay_signed_in BOOLEAN NOT NULL,
    transport TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE mfa_verification_budgets (
    user_id BIGINT PRIMARY KEY,
    attempts INTEGER NOT NULL,
    window_ends_at TIMESTAMPTZ NOT NULL
);
COMMIT;
