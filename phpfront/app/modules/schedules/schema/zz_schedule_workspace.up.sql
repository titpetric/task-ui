-- A schedule belongs to one workspace: its folder's, the project it names,
-- or the workspace of the workflow it runs.
ALTER TABLE schedule ADD COLUMN workspace_id CHAR(26) NOT NULL DEFAULT '';

UPDATE schedule SET workspace_id = COALESCE((
    SELECT w.id FROM workspace w
    WHERE w.folder = CASE
        WHEN instr(schedule.folder, '/') > 0 THEN substr(schedule.folder, 1, instr(schedule.folder, '/') - 1)
        ELSE schedule.folder
    END
), (
    SELECT w.id FROM project p JOIN workspace w ON w.id = p.workspace_id
    WHERE instr(p.folder, '/') > 0
      AND schedule.folder <> ''
      AND substr(p.folder, instr(p.folder, '/') + 1) = CASE
          WHEN instr(schedule.folder, '/') > 0 THEN substr(schedule.folder, 1, instr(schedule.folder, '/') - 1)
          ELSE schedule.folder
      END
    ORDER BY length(p.folder) DESC
    LIMIT 1
), (
    SELECT w.id FROM workflow_step s JOIN workspace w ON w.id = (
        SELECT w2.id FROM workspace w2
        WHERE w2.folder = CASE
            WHEN instr(s.folder, '/') > 0 THEN substr(s.folder, 1, instr(s.folder, '/') - 1)
            ELSE s.folder
        END
    )
    WHERE s.workflow_id = schedule.workflow_id AND s.folder NOT IN ('', 'internal')
    LIMIT 1
), '')
WHERE workspace_id = '';

CREATE INDEX IF NOT EXISTS idx_schedule_workspace ON schedule(workspace_id, next_run_at);
