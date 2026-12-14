CREATE TABLE resource_representations (
    id bigint GENERATED ALWAYS AS IDENTITY,
    resource_version_id bigint NOT NULL,
    language_id bigint,
    kind text NOT NULL,
    media_type text,
    content_text text,
    content_json jsonb,
    storage_key text,
    locator text,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX resource_representations_resource_version_id_idx ON resource_representations (resource_version_id);
CREATE INDEX resource_representations_language_id_idx ON resource_representations (language_id);
