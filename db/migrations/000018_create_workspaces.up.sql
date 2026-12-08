CREATE TABLE workspaces (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_user_id BIGINT REFERENCES users(id),
    owner_team_id BIGINT REFERENCES teams(id),
    name TEXT NOT NULL,
    tagline TEXT NOT NULL DEFAULT '',
    logo_color TEXT NOT NULL DEFAULT 'pink',
    kind TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    CONSTRAINT workspaces_owner_check CHECK (num_nonnulls(owner_user_id, owner_team_id) = 1),
    CONSTRAINT workspaces_kind_check CHECK (kind IN ('personal', 'team') AND (owner_team_id IS NULL OR kind = 'team'))
);

CREATE INDEX workspaces_owner_user_id_idx ON workspaces (owner_user_id);
CREATE INDEX workspaces_owner_team_id_idx ON workspaces (owner_team_id);
