CREATE TABLE workspace_resource_positions (
    workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    representation_id bigint NOT NULL,
    position jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, user_id, representation_id)
);
CREATE INDEX workspace_resource_positions_user_id_idx ON workspace_resource_positions (user_id);
CREATE INDEX workspace_resource_positions_representation_id_idx ON workspace_resource_positions (representation_id);
