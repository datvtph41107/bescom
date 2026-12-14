CREATE TABLE vocabulary_items (
    id bigint GENERATED ALWAYS AS IDENTITY,
    origin_workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    language_id bigint NOT NULL,
    meaning_language_id bigint,
    resource_segment_id bigint,
    expression text NOT NULL,
    meaning text NOT NULL,
    example text,
    visibility text NOT NULL DEFAULT 'private',
    revision integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX vocabulary_items_origin_workspace_id_user_id_idx ON vocabulary_items (origin_workspace_id, user_id);
CREATE INDEX vocabulary_items_user_id_language_id_idx ON vocabulary_items (user_id, language_id);
CREATE INDEX vocabulary_items_meaning_language_id_idx ON vocabulary_items (meaning_language_id);
CREATE INDEX vocabulary_items_resource_segment_id_idx ON vocabulary_items (resource_segment_id);
