CREATE TABLE assessments (
    id bigint GENERATED ALWAYS AS IDENTITY,
    attempt_id bigint NOT NULL,
    assessor_user_id bigint,
    rubric_version_id bigint,
    origin text NOT NULL,
    criterion text NOT NULL,
    score numeric,
    max_score numeric,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX assessments_attempt_id_created_at_idx ON assessments (attempt_id, created_at);
CREATE INDEX assessments_assessor_user_id_idx ON assessments (assessor_user_id);
CREATE INDEX assessments_rubric_version_id_idx ON assessments (rubric_version_id);
