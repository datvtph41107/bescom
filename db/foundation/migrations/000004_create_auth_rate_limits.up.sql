CREATE TABLE auth_rate_limits (
    bucket_hash bytea NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    window_ends_at timestamptz NOT NULL,
    PRIMARY KEY (bucket_hash)
);
CREATE INDEX auth_rate_limits_window_ends_at_idx ON auth_rate_limits (window_ends_at);
