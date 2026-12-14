CREATE TABLE modules (
    id bigint GENERATED ALWAYS AS IDENTITY,
    code text NOT NULL,
    name text NOT NULL,
    description text,
    PRIMARY KEY (id)
);
