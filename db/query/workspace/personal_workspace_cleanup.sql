-- name: DeletePersonalWorkspaceData :one
-- The caller holds the identity lock. A conflict leaves all Reader data intact.
WITH personal_workspaces AS (
    SELECT id
    FROM workspaces
    WHERE owner_user_id = sqlc.arg(user_id)::bigint
        AND kind = 'personal'
        AND owner_team_id IS NULL
),
owned_resources AS (
    SELECT id
    FROM resources
    WHERE owner_user_id = sqlc.arg(user_id)::bigint
),
related_bindings AS (
    SELECT
        workspace_id IN (SELECT id FROM personal_workspaces) AS workspace_owned,
        resource_id IN (SELECT id FROM owned_resources) AS resource_owned
    FROM workspace_resources
),
related_notes AS (
    SELECT
        author_user_id = sqlc.arg(user_id)::bigint AS note_owned,
        workspace_id IN (SELECT id FROM personal_workspaces) AS workspace_owned,
        resource_id IN (SELECT id FROM owned_resources) AS resource_owned
    FROM workspace_notes
),
deletion_allowed AS (
    SELECT NOT EXISTS (
        SELECT 1
        FROM related_bindings
        WHERE (workspace_owned OR resource_owned)
            AND NOT (workspace_owned AND resource_owned)
    ) AND NOT EXISTS (
        SELECT 1
        FROM related_notes
        WHERE (note_owned OR workspace_owned OR resource_owned)
            AND NOT (note_owned AND workspace_owned AND resource_owned)
    ) AS allowed
),
workspaces_to_delete AS (
    SELECT id FROM personal_workspaces WHERE (SELECT allowed FROM deletion_allowed)
),
resources_to_delete AS (
    SELECT id FROM owned_resources WHERE (SELECT allowed FROM deletion_allowed)
),
deleted_notes AS (
    DELETE FROM workspace_notes
    WHERE author_user_id = sqlc.arg(user_id)::bigint
        AND workspace_id IN (SELECT id FROM workspaces_to_delete)
        AND resource_id IN (SELECT id FROM resources_to_delete)
),
deleted_bindings AS (
    DELETE FROM workspace_resources
    WHERE workspace_id IN (SELECT id FROM workspaces_to_delete)
        AND resource_id IN (SELECT id FROM resources_to_delete)
),
deleted_resources AS (
    DELETE FROM resources WHERE id IN (SELECT id FROM resources_to_delete)
),
deleted_grants AS (
    DELETE FROM workspace_session_grants WHERE workspace_id IN (SELECT id FROM workspaces_to_delete)
),
deleted_workspaces AS (
    DELETE FROM workspaces WHERE id IN (SELECT id FROM workspaces_to_delete)
)
SELECT EXISTS (SELECT 1 FROM deletion_allowed WHERE allowed) AS allowed;
