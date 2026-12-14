CREATE TABLE profile_attempts (
    user_id bigint NOT NULL,
    language_id bigint NOT NULL,
    attempt_id bigint NOT NULL,
    added_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, language_id, attempt_id)
);
CREATE INDEX profile_attempts_attempt_id_idx ON profile_attempts (attempt_id);
