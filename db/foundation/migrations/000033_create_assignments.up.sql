CREATE TABLE assignments (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    created_by_user_id bigint NOT NULL,
    resource_version_id bigint,
    title text NOT NULL,
    instructions text,
    audience text NOT NULL,
    opens_at timestamptz,
    due_at timestamptz,
    closes_at timestamptz,
    published_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX assignments_created_by_user_id_idx ON assignments (created_by_user_id);
CREATE INDEX assignments_resource_version_id_idx ON assignments (resource_version_id);
