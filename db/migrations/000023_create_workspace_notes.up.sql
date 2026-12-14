-- Note and immutable source remain distinct. Quote is an optional unique
-- occurrence in revision 1, validated in the same transaction as insertion.
CREATE TABLE workspace_notes (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id BIGINT NOT NULL,
    resource_id BIGINT NOT NULL,
    author_user_id BIGINT NOT NULL,
    quote TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp()
);
CREATE INDEX workspace_notes_binding_idx ON workspace_notes(workspace_id,resource_id,id);
CREATE INDEX workspace_notes_author_idx ON workspace_notes(author_user_id);
