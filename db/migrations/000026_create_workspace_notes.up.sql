-- Note and immutable source remain distinct. Quote is an optional unique
-- occurrence in revision 1, validated in the same transaction as insertion.
CREATE TABLE workspace_notes (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id BIGINT NOT NULL,
    resource_id BIGINT NOT NULL,
    author_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    quote TEXT NOT NULL DEFAULT '' CHECK (octet_length(quote)<=1000),
    body TEXT NOT NULL CHECK (octet_length(body) BETWEEN 1 AND 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    FOREIGN KEY (workspace_id,resource_id) REFERENCES workspace_resources(workspace_id,resource_id) ON DELETE CASCADE
);
CREATE INDEX workspace_notes_binding_idx ON workspace_notes(workspace_id,resource_id,id);
CREATE INDEX workspace_notes_author_idx ON workspace_notes(author_user_id);
