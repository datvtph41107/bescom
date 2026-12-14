CREATE TABLE package_versions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    package_id bigint NOT NULL,
    created_by_user_id bigint,
    version_number integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX package_versions_created_by_user_id_idx ON package_versions (created_by_user_id);
