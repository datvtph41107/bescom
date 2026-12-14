-- name: AttachOwnedResource :one
-- Return the eligible resource ID for both a new and an existing binding.
WITH eligible_resource AS (
    SELECT r.id
    FROM resources r
    JOIN workspaces w ON w.id = sqlc.arg(workspace_id)::bigint
    WHERE r.id = sqlc.arg(resource_id)::bigint
        AND r.owner_user_id = sqlc.arg(user_id)::bigint
        AND w.kind = 'personal'
        AND w.owner_user_id = r.owner_user_id
),
inserted_binding AS (
    INSERT INTO workspace_resources (workspace_id, resource_id)
    SELECT sqlc.arg(workspace_id)::bigint, id
    FROM eligible_resource
    ON CONFLICT DO NOTHING
    RETURNING resource_id
)
SELECT id
FROM eligible_resource;

-- name: ListWorkspaceResources :many
SELECT jsonb_build_object(
    'id', r.id::text,
    'title', r.title,
    'language', r.language,
    'createdAt', r.created_at,
    'version', 1
)::jsonb AS data
FROM workspace_resources wr
JOIN resources r ON r.id = wr.resource_id
WHERE wr.workspace_id = sqlc.arg(workspace_id)::bigint
    AND r.owner_user_id = sqlc.arg(user_id)::bigint
ORDER BY wr.added_at DESC, r.id DESC;

-- name: GetWorkspaceResource :one
WITH accessible_resource AS (
    SELECT wr.workspace_id, r.id, r.title, r.body, r.language, r.created_at
    FROM workspace_resources wr
    JOIN resources r ON r.id = wr.resource_id
    WHERE wr.workspace_id = sqlc.arg(workspace_id)::bigint
        AND r.id = sqlc.arg(resource_id)::bigint
        AND r.owner_user_id = sqlc.arg(user_id)::bigint
)
SELECT jsonb_build_object(
    'workspaceId', r.workspace_id::text,
    'resource', jsonb_build_object(
        'id', r.id::text,
        'title', r.title,
        'body', r.body,
        'language', r.language,
        'createdAt', r.created_at,
        'version', 1
    ),
    'notes', COALESCE(
        (
            SELECT jsonb_agg(
                jsonb_build_object(
                    'id', n.id::text,
                    'quote', n.quote,
                    'body', n.body,
                    'createdAt', n.created_at
                ) ORDER BY n.id DESC
            )
            FROM workspace_notes n
            WHERE n.workspace_id = r.workspace_id
                AND n.resource_id = r.id
                AND n.author_user_id = sqlc.arg(user_id)::bigint
        ),
        '[]'::jsonb
    )
)::jsonb AS data
FROM accessible_resource r;

-- name: GetWorkspaceResourceBody :one
SELECT r.body
FROM workspace_resources wr
JOIN resources r ON r.id = wr.resource_id
WHERE wr.workspace_id = sqlc.arg(workspace_id)::bigint
    AND r.id = sqlc.arg(resource_id)::bigint
    AND r.owner_user_id = sqlc.arg(user_id)::bigint;

-- name: CountWorkspaceResources :one
SELECT count(*)::bigint
FROM workspace_resources
WHERE workspace_id = sqlc.arg(workspace_id)::bigint;

-- name: DetachWorkspaceResource :execrows
DELETE FROM workspace_resources wr
WHERE wr.workspace_id = sqlc.arg(workspace_id)::bigint
    AND wr.resource_id = sqlc.arg(resource_id)::bigint
    AND NOT EXISTS (
        SELECT 1
        FROM workspace_notes n
        WHERE n.workspace_id = wr.workspace_id
            AND n.resource_id = wr.resource_id
    )
    AND EXISTS (
        SELECT 1
        FROM resources r
        WHERE r.id = wr.resource_id
            AND r.owner_user_id = sqlc.arg(user_id)::bigint
    );
