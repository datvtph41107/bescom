CREATE TABLE activities (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    user_id bigint NOT NULL,
    language_id bigint,
    resource_version_id bigint,
    assignment_id bigint,
    learning_plan_item_id bigint,
    workspace_kit_id bigint,
    kit_contract_version integer,
    kit_configuration jsonb,
    kind text NOT NULL,
    started_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz,
    PRIMARY KEY (id)
);
CREATE INDEX activities_workspace_id_user_id_started_at_idx ON activities (workspace_id, user_id, started_at);
CREATE INDEX activities_user_id_started_at_idx ON activities (user_id, started_at);
CREATE INDEX activities_language_id_idx ON activities (language_id);
CREATE INDEX activities_resource_version_id_idx ON activities (resource_version_id);
CREATE INDEX activities_assignment_id_idx ON activities (assignment_id);
CREATE INDEX activities_learning_plan_item_id_idx ON activities (learning_plan_item_id);
CREATE INDEX activities_workspace_kit_id_idx ON activities (workspace_kit_id);
