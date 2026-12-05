-- A workflow run belongs to the workspace of its steps, else of its workflow.
ALTER TABLE workflow_run ADD COLUMN workspace_id CHAR(26) NOT NULL DEFAULT '';

UPDATE workflow_run SET workspace_id = COALESCE((
    SELECT w.id FROM workflow_run_step s
    JOIN workspace w ON w.id = (
        SELECT w2.id FROM workspace w2
        WHERE w2.folder = CASE
            WHEN instr(s.folder, '/') > 0 THEN substr(s.folder, 1, instr(s.folder, '/') - 1)
            ELSE s.folder
        END
    )
    WHERE s.workflow_run_id = workflow_run.id
    GROUP BY w.id
    ORDER BY COUNT(*) DESC, w.id
    LIMIT 1
), (
    SELECT wf.workspace_id FROM workflow wf WHERE wf.id = workflow_run.workflow_id
), '')
WHERE workspace_id = '';

CREATE INDEX IF NOT EXISTS idx_workflow_run_workspace ON workflow_run(workspace_id, started_at);
