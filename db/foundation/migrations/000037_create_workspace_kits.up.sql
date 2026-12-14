CREATE TABLE workspace_kits (
    id bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL,
    kit_id bigint NOT NULL,
    source_package_kit_id bigint,
    contract_version integer NOT NULL,
    configuration jsonb NOT NULL DEFAULT '{}'::jsonb,
    revision integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id)
);
CREATE INDEX workspace_kits_workspace_id_kit_id_idx ON workspace_kits (workspace_id, kit_id);
CREATE INDEX workspace_kits_kit_id_idx ON workspace_kits (kit_id);
CREATE INDEX workspace_kits_source_package_kit_id_idx ON workspace_kits (source_package_kit_id);
