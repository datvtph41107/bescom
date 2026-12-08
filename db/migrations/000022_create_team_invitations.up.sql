CREATE TABLE team_invitations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    inviter_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('admin', 'member')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    expires_at TIMESTAMPTZ NOT NULL,
    UNIQUE (team_id, user_id),
    CHECK (inviter_user_id <> user_id),
    CHECK (expires_at > created_at)
);
CREATE INDEX team_invitations_user_id_idx ON team_invitations (user_id);
CREATE INDEX team_invitations_inviter_user_id_idx ON team_invitations (inviter_user_id);
CREATE INDEX team_invitations_expires_at_idx ON team_invitations (expires_at);
