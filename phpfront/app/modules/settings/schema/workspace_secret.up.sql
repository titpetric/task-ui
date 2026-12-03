-- workspace_id names the workspace row whose runs get the secret, the
-- relationship a scope of workspace:<folder> or a bare folder names.
ALTER TABLE secret ADD COLUMN workspace_id CHAR(26) NOT NULL DEFAULT '';

UPDATE secret SET workspace_id = (
    SELECT w.id FROM workspace w WHERE secret.scope = 'workspace:' || w.folder
) WHERE scope LIKE 'workspace:%';

UPDATE secret SET workspace_id = (
    SELECT w.id FROM workspace w WHERE w.folder = secret.scope
) WHERE workspace_id = '' AND scope IN (SELECT folder FROM workspace);

CREATE INDEX IF NOT EXISTS idx_secret_workspace_id ON secret(workspace_id);
