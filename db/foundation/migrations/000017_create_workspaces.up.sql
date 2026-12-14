CREATE TABLE workspaces (
    id bigint GENERATED ALWAYS AS IDENTITY,
    owner_user_id bigint,
    owner_team_id bigint,
    target_language_id bigint,
    name text NOT NULL,
    description text,
    logo_color text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX workspaces_owner_user_id_idx ON workspaces (owner_user_id);
CREATE INDEX workspaces_owner_team_id_idx ON workspaces (owner_team_id);
CREATE INDEX workspaces_target_language_id_idx ON workspaces (target_language_id);
