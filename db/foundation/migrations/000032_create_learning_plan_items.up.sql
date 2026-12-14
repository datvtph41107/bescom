CREATE TABLE learning_plan_items (
    id bigint GENERATED ALWAYS AS IDENTITY,
    plan_id bigint NOT NULL,
    resource_version_id bigint,
    position integer NOT NULL,
    title text NOT NULL,
    scheduled_for date,
    planned_seconds integer,
    PRIMARY KEY (id)
);
CREATE INDEX learning_plan_items_resource_version_id_idx ON learning_plan_items (resource_version_id);
