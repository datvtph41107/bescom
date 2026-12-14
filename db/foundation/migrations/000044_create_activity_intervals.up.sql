CREATE TABLE activity_intervals (
    id bigint GENERATED ALWAYS AS IDENTITY,
    activity_id bigint NOT NULL,
    kind text NOT NULL,
    origin text NOT NULL,
    started_at timestamptz NOT NULL,
    ended_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX activity_intervals_activity_id_started_at_idx ON activity_intervals (activity_id, started_at);
