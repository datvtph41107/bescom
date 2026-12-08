CREATE TABLE teams (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_user_id BIGINT NOT NULL REFERENCES users(id),
    name TEXT NOT NULL,
    tagline TEXT NOT NULL DEFAULT '',
    logo_color TEXT NOT NULL DEFAULT 'pink',
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    CONSTRAINT teams_name_check CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT teams_tagline_check CHECK (char_length(tagline) <= 140),
    CONSTRAINT teams_logo_color_check CHECK (logo_color IN ('pink', 'orange', 'blue', 'purple', 'green'))
);

CREATE INDEX teams_owner_user_id_idx ON teams (owner_user_id);
