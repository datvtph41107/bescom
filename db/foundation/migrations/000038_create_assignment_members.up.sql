CREATE TABLE assignment_members (
    assignment_id bigint NOT NULL,
    user_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (assignment_id, user_id)
);
CREATE INDEX assignment_members_user_id_idx ON assignment_members (user_id);
