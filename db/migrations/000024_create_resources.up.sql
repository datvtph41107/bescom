-- Initial personal, user-authored text resource. Immutable content, revision 1.
CREATE TABLE resources (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 100),
    body TEXT NOT NULL CHECK (octet_length(body) BETWEEN 1 AND 6000),
    language TEXT NOT NULL CHECK (language IN ('en','vi','und')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp()
);
CREATE INDEX resources_owner_user_id_idx ON resources(owner_user_id,id);
