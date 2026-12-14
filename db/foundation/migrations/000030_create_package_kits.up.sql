CREATE TABLE package_kits (
    id bigint GENERATED ALWAYS AS IDENTITY,
    package_version_id bigint NOT NULL,
    kit_id bigint NOT NULL,
    contract_version integer NOT NULL,
    configuration jsonb NOT NULL DEFAULT '{}'::jsonb,
    sort_order integer NOT NULL DEFAULT 0,
    PRIMARY KEY (id)
);
CREATE INDEX package_kits_package_version_id_sort_order_idx ON package_kits (package_version_id, sort_order);
CREATE INDEX package_kits_kit_id_idx ON package_kits (kit_id);
