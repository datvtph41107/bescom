CREATE TABLE workspace_notes (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    resource_segment_id bigint,
    body text NOT NULL,
    visibility text NOT NULL DEFAULT 'private',
    revision integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX workspace_notes_workspace_id_user_id_idx ON workspace_notes (workspace_id, user_id);
CREATE INDEX workspace_notes_resource_segment_id_idx ON workspace_notes (resource_segment_id);
CREATE INDEX workspace_notes_user_id_idx ON workspace_notes (user_id);
