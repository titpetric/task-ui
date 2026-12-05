-- An artifact belongs to the workspace of its run, else of its folder. An
-- artifact with neither is legacy and is read by the instance alone.
ALTER TABLE artifact ADD COLUMN workspace_id CHAR(26) NOT NULL DEFAULT '';

UPDATE artifact SET workspace_id = COALESCE((
    SELECT r.workspace_id FROM run r WHERE r.id = artifact.run_id
), (
    SELECT w.id FROM workspace w
    WHERE w.folder = CASE
        WHEN instr(artifact.folder, '/') > 0 THEN substr(artifact.folder, 1, instr(artifact.folder, '/') - 1)
        ELSE artifact.folder
    END
), '')
WHERE workspace_id = '';

CREATE INDEX IF NOT EXISTS idx_artifact_workspace ON artifact(workspace_id, created_at);
