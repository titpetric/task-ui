-- thread_import: every note root becomes a thread, its kind the meaning the
-- note carried in its channel, workspace, run or workflow run.
INSERT INTO thread (id, workspace_id, project_id, folder, kind, title, user_id, user_name, agent, state, about_run_id, about_workflow_run_id, origin, area, fork_of, report_markdown, deleted_at, created_at, updated_at)
SELECT
    n.id,
    CASE
        WHEN n.workspace_id IN (SELECT id FROM workspace) THEN n.workspace_id
        ELSE COALESCE((SELECT w.id FROM workspace w WHERE w.folder = n.workspace_id), n.workspace_id)
    END,
    COALESCE((SELECT p.id FROM project p WHERE p.folder <> '' AND (n.dir = p.folder OR n.dir LIKE p.folder || '/%') ORDER BY length(p.folder) DESC LIMIT 1), ''),
    n.dir,
    CASE
        WHEN n.channel = 'chat' THEN 'chat'
        WHEN n.about_workflow_run_id <> '' THEN 'workflow'
        WHEN n.about_run_id <> '' THEN 'run'
        WHEN n.workspace_id <> '' THEN 'prompt'
        ELSE 'note'
    END,
    substr(trim(substr(trim(n.body), 1, CASE WHEN instr(trim(n.body), char(10)) > 0 THEN instr(trim(n.body), char(10)) - 1 ELSE length(trim(n.body)) END)), 1, 80),
    n.user_id, n.user_name, n.agent, n.state, n.about_run_id, n.about_workflow_run_id,
    n.origin, n.area, n.fork_of, '', n.deleted_at, n.created_at, n.updated_at
FROM note n
WHERE n.parent_id = '' AND NOT EXISTS (SELECT 1 FROM thread t WHERE t.id = n.id);
