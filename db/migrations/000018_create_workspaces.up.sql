CREATE TABLE workspaces (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_user_id BIGINT,
    owner_team_id BIGINT,
    name TEXT NOT NULL,
    tagline TEXT NOT NULL DEFAULT '',
    logo_color TEXT NOT NULL DEFAULT 'pink',
    kind TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp()
);

CREATE INDEX workspaces_owner_user_id_idx ON workspaces (owner_user_id);
CREATE INDEX workspaces_owner_team_id_idx ON workspaces (owner_team_id);
