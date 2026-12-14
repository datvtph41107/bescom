CREATE TABLE workspace_resources (
    workspace_id bigint NOT NULL,
    resource_id bigint NOT NULL,
    resource_version_id bigint,
    added_by_user_id bigint NOT NULL,
    added_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, resource_id)
);
CREATE INDEX workspace_resources_resource_id_idx ON workspace_resources (resource_id);
CREATE INDEX workspace_resources_resource_version_id_idx ON workspace_resources (resource_version_id);
CREATE INDEX workspace_resources_added_by_user_id_idx ON workspace_resources (added_by_user_id);
