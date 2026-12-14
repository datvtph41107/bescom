CREATE TABLE learning_plans (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    created_by_user_id bigint NOT NULL,
    name text NOT NULL,
    goal text,
    start_date date,
    end_date date,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX learning_plans_created_by_user_id_idx ON learning_plans (created_by_user_id);
