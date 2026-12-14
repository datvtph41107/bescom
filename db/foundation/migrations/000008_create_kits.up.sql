CREATE TABLE kits (
    id bigint GENERATED ALWAYS AS IDENTITY,
    code text NOT NULL,
    name text NOT NULL,
    description text,
    PRIMARY KEY (id)
);
