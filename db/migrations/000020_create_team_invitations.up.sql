CREATE TABLE team_invitations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    team_id BIGINT NOT NULL,
    inviter_user_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    role TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX team_invitations_user_id_idx ON team_invitations (user_id);
CREATE INDEX team_invitations_inviter_user_id_idx ON team_invitations (inviter_user_id);
CREATE INDEX team_invitations_expires_at_idx ON team_invitations (expires_at);
CREATE INDEX team_invitations_team_user_idx ON team_invitations(team_id,user_id);
