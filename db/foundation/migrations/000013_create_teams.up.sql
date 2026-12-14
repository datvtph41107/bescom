CREATE TABLE teams (
    id bigint GENERATED ALWAYS AS IDENTITY,
    owner_user_id bigint NOT NULL,
    name text NOT NULL,
    description text,
    logo_color text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX teams_owner_user_id_idx ON teams (owner_user_id);
