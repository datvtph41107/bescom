CREATE TABLE resources (
    id bigint GENERATED ALWAYS AS IDENTITY,
    owner_user_id bigint,
    owner_team_id bigint,
    created_by_user_id bigint,
    language_id bigint,
    owner_kind text NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    visibility text NOT NULL DEFAULT 'private',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX resources_owner_user_id_idx ON resources (owner_user_id);
CREATE INDEX resources_owner_team_id_idx ON resources (owner_team_id);
CREATE INDEX resources_language_id_kind_idx ON resources (language_id, kind);
CREATE INDEX resources_created_by_user_id_idx ON resources (created_by_user_id);
