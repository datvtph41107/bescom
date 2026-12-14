CREATE TABLE languages (
    id bigint GENERATED ALWAYS AS IDENTITY,
    code text NOT NULL,
    name text NOT NULL,
    PRIMARY KEY (id)
);
