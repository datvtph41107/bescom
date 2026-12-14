CREATE TABLE resource_segments (
    id bigint GENERATED ALWAYS AS IDENTITY,
    representation_id bigint NOT NULL,
    selector_type text NOT NULL,
    selector jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX resource_segments_representation_id_idx ON resource_segments (representation_id);
