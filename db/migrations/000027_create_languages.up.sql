CREATE TABLE languages (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code text NOT NULL,
    name text NOT NULL
);

INSERT INTO languages (code, name) VALUES ('en', 'English'), ('vi', 'Vietnamese');
