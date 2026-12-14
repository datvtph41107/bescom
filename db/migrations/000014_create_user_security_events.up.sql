CREATE TABLE user_security_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    event TEXT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp()
);

CREATE INDEX user_security_events_user_id_occurred_at_idx ON user_security_events(user_id,occurred_at);
