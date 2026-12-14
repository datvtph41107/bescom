CREATE TABLE user_security_settings (
    user_id bigint NOT NULL,
    password_reset_hash bytea,
    password_reset_issued_at timestamptz,
    password_reset_expires_at timestamptz,
    google_auto_link_allowed boolean NOT NULL DEFAULT false,
    PRIMARY KEY (user_id)
);
