-- A run belongs to one workspace. The folder's first segment names it.
ALTER TABLE run ADD COLUMN workspace_id CHAR(26) NOT NULL DEFAULT '';

UPDATE run SET workspace_id = COALESCE((
    SELECT w.id FROM workspace w
    WHERE w.folder = CASE
        WHEN instr(run.folder, '/') > 0 THEN substr(run.folder, 1, instr(run.folder, '/') - 1)
        ELSE run.folder
    END
), '')
WHERE workspace_id = '';

CREATE INDEX IF NOT EXISTS idx_run_workspace_started ON run(workspace_id, started_at);
