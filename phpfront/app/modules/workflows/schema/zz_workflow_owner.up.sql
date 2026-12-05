-- A workflow belongs to the workspace most of its steps run in, else to the
-- workspace of its prompt folder.
ALTER TABLE workflow ADD COLUMN workspace_id CHAR(26) NOT NULL DEFAULT '';

UPDATE workflow SET workspace_id = COALESCE((
    SELECT w.id FROM workflow_step s
    JOIN workspace w ON w.id = (
        SELECT w2.id FROM workspace w2
        WHERE w2.folder = CASE
            WHEN instr(s.folder, '/') > 0 THEN substr(s.folder, 1, instr(s.folder, '/') - 1)
            ELSE s.folder
        END
    )
    WHERE s.workflow_id = workflow.id
    GROUP BY w.id
    ORDER BY COUNT(*) DESC, w.id
    LIMIT 1
), (
    SELECT w.id FROM workspace w
    WHERE w.folder = CASE
        WHEN instr(workflow.prompt_folder, '/') > 0 THEN substr(workflow.prompt_folder, 1, instr(workflow.prompt_folder, '/') - 1)
        ELSE workflow.prompt_folder
    END
), '')
WHERE workspace_id = '';

CREATE INDEX IF NOT EXISTS idx_workflow_workspace ON workflow(workspace_id, name);

-- A prompt or summary step with no folder runs in its workflow's workspace home.
UPDATE workflow_step SET folder = COALESCE((
    SELECT w.folder FROM workspace w WHERE w.id = (
        SELECT wf.workspace_id FROM workflow wf WHERE wf.id = workflow_step.workflow_id
    )
), folder)
WHERE folder = '' AND kind IN ('prompt', 'summary');
