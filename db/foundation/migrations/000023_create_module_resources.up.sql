CREATE TABLE module_resources (
    module_id bigint NOT NULL,
    resource_id bigint NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    PRIMARY KEY (module_id, resource_id)
);
CREATE INDEX module_resources_resource_id_idx ON module_resources (resource_id);
