-- name: CountResourceNotes :one
SELECT count(*)::bigint
FROM workspace_notes
WHERE workspace_id = sqlc.arg(workspace_id)::bigint
    AND resource_id = sqlc.arg(resource_id)::bigint;

-- name: CreateWorkspaceNote :one
INSERT INTO workspace_notes (workspace_id, resource_id, author_user_id, quote, body)
VALUES (
    sqlc.arg(workspace_id)::bigint,
    sqlc.arg(resource_id)::bigint,
    sqlc.arg(user_id)::bigint,
    sqlc.arg(quote)::text,
    sqlc.arg(body)::text
)
RETURNING id;

-- name: DeleteOwnWorkspaceNote :execrows
DELETE FROM workspace_notes
WHERE id = sqlc.arg(note_id)::bigint
    AND workspace_id = sqlc.arg(workspace_id)::bigint
    AND resource_id = sqlc.arg(resource_id)::bigint
    AND author_user_id = sqlc.arg(user_id)::bigint;
