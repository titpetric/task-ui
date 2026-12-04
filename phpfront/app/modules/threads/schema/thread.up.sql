-- thread: a conversation on the board, a prompt asked from a page, a chat
-- with another user, or the work on a run. A thread holds its opening
-- comment, whose ID is the thread's, and the replies under it.
CREATE TABLE IF NOT EXISTS thread (
    id CHAR(26) PRIMARY KEY NOT NULL,
    workspace_id CHAR(26) NOT NULL DEFAULT '',
    project_id CHAR(26) NOT NULL DEFAULT '',
    -- folder is where a prompt runs, the folder and the directory inside it
    -- as a slash path, or _ for the root.
    folder TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL DEFAULT 'note' CHECK (kind IN ('note', 'prompt', 'chat', 'run', 'workflow')),
    title TEXT NOT NULL DEFAULT '',
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    agent TEXT NOT NULL DEFAULT '',
    -- state is how the agent's work on the thread goes: empty for a thread
    -- that instructs nobody, open, working, done or failed.
    state TEXT NOT NULL DEFAULT '' CHECK (state IN ('', 'open', 'working', 'done', 'failed')),
    -- run_id is the run the agent works the thread in.
    run_id CHAR(26) NOT NULL DEFAULT '',
    about_run_id CHAR(26) NOT NULL DEFAULT '',
    about_workflow_run_id CHAR(26) NOT NULL DEFAULT '',
    origin TEXT NOT NULL DEFAULT '',
    area TEXT NOT NULL DEFAULT '',
    fork_of TEXT NOT NULL DEFAULT '',
    report_markdown TEXT NOT NULL DEFAULT '',
    deleted_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_thread_workspace ON thread(workspace_id, folder);
CREATE INDEX IF NOT EXISTS idx_thread_project ON thread(project_id);
CREATE INDEX IF NOT EXISTS idx_thread_state ON thread(state);
CREATE INDEX IF NOT EXISTS idx_thread_run ON thread(run_id);
CREATE INDEX IF NOT EXISTS idx_thread_about_run ON thread(about_run_id);
CREATE INDEX IF NOT EXISTS idx_thread_about_workflow_run ON thread(about_workflow_run_id);
CREATE INDEX IF NOT EXISTS idx_thread_origin ON thread(origin);
CREATE INDEX IF NOT EXISTS idx_thread_deleted ON thread(deleted_at);
