CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY,
    name text,
    email text NOT NULL,
    password_hash text,
    google_user_id text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
