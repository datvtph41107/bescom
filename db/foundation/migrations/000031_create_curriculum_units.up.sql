CREATE TABLE curriculum_units (
    id bigint GENERATED ALWAYS AS IDENTITY,
    curriculum_version_id bigint NOT NULL,
    material_version_id bigint,
    position integer NOT NULL,
    title text NOT NULL,
    objectives text,
    PRIMARY KEY (id)
);
CREATE INDEX curriculum_units_material_version_id_idx ON curriculum_units (material_version_id);
