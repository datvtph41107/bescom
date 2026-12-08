BEGIN;
LOCK TABLE workspaces, workspace_members, workspace_invitations IN ACCESS EXCLUSIVE MODE;
-- Refuse destructive cutover if any old collaboration record remains.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM workspace_members)
       OR EXISTS (SELECT 1 FROM workspace_invitations)
       OR EXISTS (SELECT 1 FROM workspaces WHERE kind='team' AND owner_team_id IS NULL) THEN
        RAISE EXCEPTION 'legacy workspace collaboration exists; explicit migration plan required';
    END IF;
END $$;
ALTER TABLE workspaces DROP CONSTRAINT workspaces_kind_check;
ALTER TABLE workspaces ADD CONSTRAINT workspaces_kind_check CHECK (
    (kind='personal' AND owner_user_id IS NOT NULL AND owner_team_id IS NULL)
    OR (kind='team' AND owner_user_id IS NULL AND owner_team_id IS NOT NULL)
);
DROP TABLE workspace_invitations;
DROP TABLE workspace_members;
COMMIT;
