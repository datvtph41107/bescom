-- A binding is not a new resource or permission. Only personal owner
-- bindings are supported by the initial HTTP operations.
CREATE TABLE workspace_resources (
    workspace_id BIGINT NOT NULL,
    resource_id BIGINT NOT NULL,
    added_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    PRIMARY KEY (workspace_id,resource_id)
);
CREATE INDEX workspace_resources_resource_id_idx ON workspace_resources(resource_id);
