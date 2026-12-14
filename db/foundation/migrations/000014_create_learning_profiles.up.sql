CREATE TABLE learning_profiles (
    user_id bigint NOT NULL,
    language_id bigint NOT NULL,
    goal text,
    self_reported_level text,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, language_id)
);
CREATE INDEX learning_profiles_language_id_idx ON learning_profiles (language_id);
