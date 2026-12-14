CREATE TABLE resource_grants (
    id bigint GENERATED ALWAYS AS IDENTITY,
    resource_id bigint NOT NULL,
    grantee_user_id bigint,
    grantee_team_id bigint,
    granted_by_user_id bigint NOT NULL,
    can_use boolean NOT NULL DEFAULT false,
    can_edit boolean NOT NULL DEFAULT false,
    can_share boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    PRIMARY KEY (id)
);
CREATE INDEX resource_grants_grantee_user_id_idx ON resource_grants (grantee_user_id);
CREATE INDEX resource_grants_grantee_team_id_idx ON resource_grants (grantee_team_id);
CREATE INDEX resource_grants_granted_by_user_id_idx ON resource_grants (granted_by_user_id);
