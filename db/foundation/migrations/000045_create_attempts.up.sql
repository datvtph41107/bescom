CREATE TABLE attempts (
    id bigint GENERATED ALWAYS AS IDENTITY,
    activity_id bigint NOT NULL,
    attempt_number integer NOT NULL,
    response jsonb,
    conditions jsonb,
    assistance text NOT NULL DEFAULT 'unknown',
    started_at timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    PRIMARY KEY (id)
);
