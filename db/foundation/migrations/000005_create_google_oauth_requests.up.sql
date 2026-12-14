CREATE TABLE google_oauth_requests (
    state_hash bytea NOT NULL,
    browser_hash bytea NOT NULL,
    code_verifier text NOT NULL,
    intent text NOT NULL,
    session_hash bytea,
    stay_signed_in boolean NOT NULL DEFAULT false,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (state_hash)
);
CREATE INDEX google_oauth_requests_expires_at_idx ON google_oauth_requests (expires_at);
