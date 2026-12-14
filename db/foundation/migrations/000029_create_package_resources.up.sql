CREATE TABLE package_resources (
    package_version_id bigint NOT NULL,
    resource_version_id bigint NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    PRIMARY KEY (package_version_id, resource_version_id)
);
CREATE INDEX package_resources_resource_version_id_idx ON package_resources (resource_version_id);
