-- name: CountOwnResources :one
SELECT count(*)::bigint FROM resources WHERE owner_user_id=sqlc.arg(user_id)::bigint;

-- name: CreateOwnedResource :one
INSERT INTO resources(owner_user_id,title,body,language)
VALUES(sqlc.arg(user_id)::bigint,sqlc.arg(title)::text,sqlc.arg(body)::text,sqlc.arg(language)::text)
RETURNING id;

-- name: ListOwnResources :many
SELECT jsonb_build_object('id',id::text,'title',title,'language',language,'createdAt',created_at,'version',1)::jsonb AS data
FROM resources WHERE owner_user_id=sqlc.arg(user_id)::bigint ORDER BY id DESC;

-- name: GetOwnResource :one
SELECT jsonb_build_object('id',id::text,'title',title,'body',body,'language',language,'createdAt',created_at,'version',1)::jsonb AS data
FROM resources WHERE id=sqlc.arg(resource_id)::bigint AND owner_user_id=sqlc.arg(user_id)::bigint;

-- name: AttachOwnedResource :one
WITH eligible AS (
  SELECT r.id FROM resources r JOIN workspaces w ON w.id=sqlc.arg(workspace_id)::bigint
  WHERE r.id=sqlc.arg(resource_id)::bigint AND r.owner_user_id=sqlc.arg(user_id)::bigint
    AND w.kind='personal' AND w.owner_user_id=r.owner_user_id
), linked AS (
  INSERT INTO workspace_resources(workspace_id,resource_id)
  SELECT sqlc.arg(workspace_id)::bigint,id FROM eligible ON CONFLICT DO NOTHING RETURNING resource_id
)
SELECT id FROM eligible;

-- name: ListWorkspaceResources :many
SELECT jsonb_build_object('id',r.id::text,'title',r.title,'language',r.language,'createdAt',r.created_at,'version',1)::jsonb AS data
FROM workspace_resources wr JOIN resources r ON r.id=wr.resource_id
WHERE wr.workspace_id=sqlc.arg(workspace_id)::bigint AND r.owner_user_id=sqlc.arg(user_id)::bigint
ORDER BY wr.added_at DESC,r.id DESC;

-- name: GetWorkspaceResource :one
SELECT jsonb_build_object(
  'workspaceId',wr.workspace_id::text,
  'resource',jsonb_build_object('id',r.id::text,'title',r.title,'body',r.body,'language',r.language,'createdAt',r.created_at,'version',1),
  'notes',COALESCE((SELECT jsonb_agg(jsonb_build_object('id',n.id::text,'quote',n.quote,'body',n.body,'createdAt',n.created_at) ORDER BY n.id DESC)
     FROM workspace_notes n WHERE n.workspace_id=wr.workspace_id AND n.resource_id=r.id AND n.author_user_id=sqlc.arg(user_id)::bigint),'[]'::jsonb)
)::jsonb AS data
FROM workspace_resources wr JOIN resources r ON r.id=wr.resource_id
WHERE wr.workspace_id=sqlc.arg(workspace_id)::bigint AND r.id=sqlc.arg(resource_id)::bigint AND r.owner_user_id=sqlc.arg(user_id)::bigint;

-- name: GetWorkspaceResourceBody :one
SELECT r.body FROM workspace_resources wr JOIN resources r ON r.id=wr.resource_id
WHERE wr.workspace_id=sqlc.arg(workspace_id)::bigint AND r.id=sqlc.arg(resource_id)::bigint AND r.owner_user_id=sqlc.arg(user_id)::bigint;

-- name: CountWorkspaceResources :one
SELECT count(*)::bigint FROM workspace_resources WHERE workspace_id=sqlc.arg(workspace_id)::bigint;

-- name: CountResourceNotes :one
SELECT count(*)::bigint FROM workspace_notes WHERE workspace_id=sqlc.arg(workspace_id)::bigint AND resource_id=sqlc.arg(resource_id)::bigint;

-- name: CreateWorkspaceNote :one
INSERT INTO workspace_notes(workspace_id,resource_id,author_user_id,quote,body)
VALUES(sqlc.arg(workspace_id)::bigint,sqlc.arg(resource_id)::bigint,sqlc.arg(user_id)::bigint,sqlc.arg(quote)::text,sqlc.arg(body)::text)
RETURNING id;

-- name: DeleteOwnWorkspaceNote :execrows
DELETE FROM workspace_notes WHERE id=sqlc.arg(note_id)::bigint
AND workspace_id=sqlc.arg(workspace_id)::bigint AND resource_id=sqlc.arg(resource_id)::bigint AND author_user_id=sqlc.arg(user_id)::bigint;

-- name: DetachWorkspaceResource :execrows
DELETE FROM workspace_resources wr WHERE wr.workspace_id=sqlc.arg(workspace_id)::bigint
AND wr.resource_id=sqlc.arg(resource_id)::bigint
AND NOT EXISTS(SELECT 1 FROM workspace_notes n WHERE n.workspace_id=wr.workspace_id AND n.resource_id=wr.resource_id)
AND EXISTS(SELECT 1 FROM resources r WHERE r.id=wr.resource_id AND r.owner_user_id=sqlc.arg(user_id)::bigint);

-- name: DeleteUnusedOwnedResource :execrows
DELETE FROM resources r WHERE r.id=sqlc.arg(resource_id)::bigint AND r.owner_user_id=sqlc.arg(user_id)::bigint
AND NOT EXISTS(SELECT 1 FROM workspace_resources wr WHERE wr.resource_id=r.id)
AND NOT EXISTS(SELECT 1 FROM workspace_notes n WHERE n.resource_id=r.id);
