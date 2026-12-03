-- note.workspace_id names a workspace row, as note_workspace.up.sql says.
-- Rows written before the runner answered the row ID hold the folder name.
UPDATE note SET workspace_id = (
    SELECT w.id FROM workspace w WHERE w.folder = note.workspace_id
) WHERE workspace_id IN (SELECT folder FROM workspace);
