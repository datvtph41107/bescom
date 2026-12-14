CREATE TABLE workspace_annotations (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    resource_segment_id bigint NOT NULL,
    kind text NOT NULL,
    visibility text NOT NULL DEFAULT 'private',
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX workspace_annotations_workspace_id_user_id_idx ON workspace_annotations (workspace_id, user_id);
CREATE INDEX workspace_annotations_resource_segment_id_idx ON workspace_annotations (resource_segment_id);
CREATE INDEX workspace_annotations_user_id_idx ON workspace_annotations (user_id);
