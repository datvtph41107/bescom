CREATE TABLE resource_derivations (
    resource_version_id bigint NOT NULL,
    source_version_id bigint NOT NULL,
    kind text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (resource_version_id, source_version_id)
);
CREATE INDEX resource_derivations_source_version_id_idx ON resource_derivations (source_version_id);
