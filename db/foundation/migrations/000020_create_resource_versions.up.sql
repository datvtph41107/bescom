CREATE TABLE resource_versions (
    id bigint GENERATED ALWAYS AS IDENTITY,
    resource_id bigint NOT NULL,
    created_by_user_id bigint,
    version_number integer NOT NULL,
    source_title text,
    source_url text,
    source_identifier text,
    source_license text,
    origin text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX resource_versions_created_by_user_id_idx ON resource_versions (created_by_user_id);
