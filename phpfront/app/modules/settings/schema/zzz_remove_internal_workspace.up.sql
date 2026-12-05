-- The internal workspace is the old root and no longer exists. Delete its
-- history, keep the board notes by moving them to a workspace, and prune the
-- workflows and schedules left with no workspace of their own.
--
-- The one empty-workspace read that stays is an artifact with no run and no
-- folder: it predates the workspace columns and is read by the instance alone.

-- Board notes and chats get their author's workspace, else the first named one.
UPDATE thread SET workspace_id = COALESCE((
    SELECT w.id FROM workspace w
    JOIN user_setting us ON us.value = w.folder
    WHERE us.user_id = thread.user_id AND us.name = 'workspace' AND w.folder <> 'internal'
    LIMIT 1
), (
    SELECT w.id FROM workspace w WHERE w.folder <> 'internal' ORDER BY w.sort, w.folder LIMIT 1
), '')
WHERE workspace_id = '' AND kind IN ('note', 'chat');

-- The workflow steps of the internal workspace go, and so does every step at
-- the old root. A workflow or run left with no step goes with them.
DELETE FROM workflow_run_step WHERE folder IN ('', 'internal');
DELETE FROM workflow_step WHERE folder IN ('', 'internal');
DELETE FROM workflow_run WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal');
DELETE FROM workflow WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal');
DELETE FROM workflow_run WHERE workflow_id NOT IN (SELECT id FROM workflow);
DELETE FROM workflow WHERE id NOT IN (SELECT workflow_id FROM workflow_step);
DELETE FROM workflow_run WHERE id NOT IN (SELECT workflow_run_id FROM workflow_run_step);

-- Schedules tied to the internal workspace, or to no workspace at all, go.
DELETE FROM schedule WHERE folder = 'internal'
    OR workspace_id = (SELECT id FROM workspace WHERE folder = 'internal')
    OR workspace_id = '';

-- The threads of the internal workspace, their comments, events, participants
-- and live sessions.
DELETE FROM comment_event WHERE comment_id IN (
    SELECT c.id FROM comment c JOIN thread t ON t.id = c.thread_id
    WHERE t.workspace_id = (SELECT id FROM workspace WHERE folder = 'internal') OR t.folder = 'internal'
);
DELETE FROM comment WHERE thread_id IN (
    SELECT id FROM thread
    WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal') OR folder = 'internal'
);
DELETE FROM thread_artifact WHERE thread_id IN (
    SELECT id FROM thread
    WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal') OR folder = 'internal'
);
DELETE FROM thread_participant WHERE thread_id IN (
    SELECT id FROM thread
    WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal') OR folder = 'internal'
);
DELETE FROM live_turn WHERE thread_id IN (
    SELECT id FROM thread
    WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal') OR folder = 'internal'
);
DELETE FROM live_session WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal')
    OR thread_id IN (
        SELECT id FROM thread
        WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal') OR folder = 'internal'
    );
DELETE FROM thread WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal') OR folder = 'internal';

-- The runs of the internal workspace, their summaries and secret reads.
DELETE FROM secret_read WHERE folder = 'internal' OR run_id IN (
    SELECT id FROM run
    WHERE folder = 'internal' OR workspace_id = (SELECT id FROM workspace WHERE folder = 'internal')
);
DELETE FROM run_summary WHERE run_id IN (
    SELECT id FROM run
    WHERE folder = 'internal' OR workspace_id = (SELECT id FROM workspace WHERE folder = 'internal')
);
DELETE FROM run WHERE folder = 'internal' OR workspace_id = (SELECT id FROM workspace WHERE folder = 'internal');

-- The instance's own records of the root.
DELETE FROM env_file WHERE folder = 'internal';
DELETE FROM artifact WHERE folder = 'internal';
DELETE FROM search_document WHERE workspace = 'internal';
DELETE FROM secret WHERE scope = 'workspace:internal'
    OR workspace_id = (SELECT id FROM workspace WHERE folder = 'internal');
DELETE FROM key_info WHERE scope = 'workspace:internal';
DELETE FROM workspace_key_grant WHERE workspace_id = (SELECT id FROM workspace WHERE folder = 'internal');
DELETE FROM project WHERE folder = 'internal'
    OR workspace_id = (SELECT id FROM workspace WHERE folder = 'internal');

DELETE FROM workspace WHERE folder = 'internal';
