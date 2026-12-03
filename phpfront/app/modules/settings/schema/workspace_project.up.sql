-- workspace_id names the workspace a project belongs to, its folder's first
-- segment for a named workspace and the internal workspace for a directory at
-- the top of the root. The folder stays the project's identity.
ALTER TABLE project ADD COLUMN workspace_id TEXT NOT NULL DEFAULT '';

UPDATE project SET workspace_id = COALESCE(
    (SELECT w.id FROM workspace w WHERE w.folder <> 'internal' AND project.folder LIKE w.folder || '/%' ORDER BY length(w.folder) DESC LIMIT 1),
    (SELECT w.id FROM workspace w WHERE w.folder = 'internal' LIMIT 1),
    ''
);
