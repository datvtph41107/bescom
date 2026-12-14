-- name: CountOwnResources :one
SELECT count(*)::bigint
FROM resources
WHERE owner_user_id = sqlc.arg(user_id)::bigint;

-- name: CreateOwnedResource :one
INSERT INTO resources (owner_user_id, title, body, language)
VALUES (
    sqlc.arg(user_id)::bigint,
    sqlc.arg(title)::text,
    sqlc.arg(body)::text,
    sqlc.arg(language)::text
)
RETURNING id;

-- name: ListOwnResources :many
SELECT jsonb_build_object(
    'id', id::text,
    'title', title,
    'language', language,
    'createdAt', created_at,
    'version', 1
)::jsonb AS data
FROM resources
WHERE owner_user_id = sqlc.arg(user_id)::bigint
ORDER BY id DESC;

-- name: GetOwnResource :one
SELECT jsonb_build_object(
    'id', id::text,
    'title', title,
    'body', body,
    'language', language,
    'createdAt', created_at,
    'version', 1
)::jsonb AS data
FROM resources
WHERE id = sqlc.arg(resource_id)::bigint
    AND owner_user_id = sqlc.arg(user_id)::bigint;

-- name: DeleteUnusedOwnedResource :execrows
DELETE FROM resources r
WHERE r.id = sqlc.arg(resource_id)::bigint
    AND r.owner_user_id = sqlc.arg(user_id)::bigint
    AND NOT EXISTS (
        SELECT 1
        FROM workspace_resources wr
        WHERE wr.resource_id = r.id
    )
    AND NOT EXISTS (
        SELECT 1
        FROM workspace_notes n
        WHERE n.resource_id = r.id
    );
