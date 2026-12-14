CREATE TABLE activity_artifacts (
    id bigint GENERATED ALWAYS AS IDENTITY,
    activity_id bigint NOT NULL,
    attempt_id bigint,
    resource_version_id bigint NOT NULL,
    kind text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX activity_artifacts_activity_id_idx ON activity_artifacts (activity_id);
CREATE INDEX activity_artifacts_attempt_id_idx ON activity_artifacts (attempt_id);
CREATE INDEX activity_artifacts_resource_version_id_idx ON activity_artifacts (resource_version_id);
