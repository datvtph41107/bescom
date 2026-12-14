CREATE TABLE team_invitations (
    id bigint GENERATED ALWAYS AS IDENTITY,
    team_id bigint NOT NULL,
    inviter_user_id bigint NOT NULL,
    code_mac bytea,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (id)
);
CREATE INDEX team_invitations_team_id_expires_at_idx ON team_invitations (team_id, expires_at);
CREATE INDEX team_invitations_inviter_user_id_idx ON team_invitations (inviter_user_id);
CREATE INDEX team_invitations_expires_at_idx ON team_invitations (expires_at);
