CREATE TABLE registrations (
    email text NOT NULL,
    password_hash text NOT NULL,
    browser_hash bytea NOT NULL,
    code_mac bytea NOT NULL,
    link_hash bytea NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    issued_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    retained_until timestamptz NOT NULL,
    PRIMARY KEY (email)
);
CREATE INDEX registrations_retained_until_idx ON registrations (retained_until);
