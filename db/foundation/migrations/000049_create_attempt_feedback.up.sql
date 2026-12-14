CREATE TABLE attempt_feedback (
    id bigint GENERATED ALWAYS AS IDENTITY,
    attempt_id bigint NOT NULL,
    author_user_id bigint,
    origin text NOT NULL,
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX attempt_feedback_attempt_id_created_at_idx ON attempt_feedback (attempt_id, created_at);
CREATE INDEX attempt_feedback_author_user_id_idx ON attempt_feedback (author_user_id);
