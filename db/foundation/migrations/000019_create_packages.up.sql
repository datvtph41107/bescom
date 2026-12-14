CREATE TABLE packages (
    id bigint GENERATED ALWAYS AS IDENTITY,
    owner_user_id bigint,
    owner_team_id bigint,
    owner_kind text NOT NULL,
    name text NOT NULL,
    description text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX packages_owner_user_id_idx ON packages (owner_user_id);
CREATE INDEX packages_owner_team_id_idx ON packages (owner_team_id);
