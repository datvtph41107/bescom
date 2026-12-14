CREATE TABLE workspace_collection_resources (
    workspace_id bigint NOT NULL,
    collection_id bigint NOT NULL,
    resource_id bigint NOT NULL,
    added_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (collection_id, resource_id)
);
CREATE INDEX workspace_collection_resources_workspace_id_resource_id_idx ON workspace_collection_resources (workspace_id, resource_id);
