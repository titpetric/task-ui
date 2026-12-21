-- The instance's tables, flattened from the migrations that accumulated them.
-- IF NOT EXISTS lets a database that recorded the old migration names apply this once.

CREATE TABLE IF NOT EXISTS artifact (
    id CHAR(26) PRIMARY KEY NOT NULL,
    run_id CHAR(26) NOT NULL,
    folder TEXT NOT NULL,
    job TEXT NOT NULL,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    byte_size INTEGER NOT NULL DEFAULT 0,
    content_type TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    commit_id TEXT NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    workspace_id CHAR(26) NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS comment (
    id CHAR(26) PRIMARY KEY NOT NULL,
    thread_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL DEFAULT '',
    mentions TEXT NOT NULL DEFAULT '',
    spoken TEXT NOT NULL DEFAULT '',
    audio_path TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT '' CHECK (state IN ('', 'open', 'working', 'done', 'failed')),
    run_id CHAR(26) NOT NULL DEFAULT '',
    agent TEXT NOT NULL DEFAULT '',
    edited_at DATETIME,
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS comment_event (
    id CHAR(26) PRIMARY KEY NOT NULL,
    comment_id CHAR(26) NOT NULL,
    run_id CHAR(26) NOT NULL DEFAULT '',
    question_id CHAR(26) NOT NULL DEFAULT '',
    seq INTEGER NOT NULL DEFAULT 0,
    kind TEXT NOT NULL CHECK (kind IN ('status', 'text', 'thinking', 'tool_use', 'tool_result', 'system', 'result', 'error')),
    tool_id TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL DEFAULT '',
    data TEXT NOT NULL DEFAULT '',
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS env_file (
    id CHAR(26) PRIMARY KEY NOT NULL,
    folder TEXT NOT NULL,
    path TEXT NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS host (
    id CHAR(26) PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    address TEXT NOT NULL,
    source TEXT NOT NULL CHECK (source IN ('manual', 'beszel')),
    login TEXT NOT NULL DEFAULT '',
    added_by TEXT NOT NULL DEFAULT '',
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS live_session (
    thread_id CHAR(26) PRIMARY KEY NOT NULL,
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    claude_session CHAR(26) NOT NULL DEFAULT '',
    dir TEXT NOT NULL DEFAULT '',
    workspace_id TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT 'idle' CHECK (state IN ('idle', 'active', 'failed')),
    error TEXT NOT NULL DEFAULT '',
    started_at DATETIME,
    last_turn_at DATETIME,
    idle_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS live_turn (
    id CHAR(26) PRIMARY KEY NOT NULL,
    thread_id CHAR(26) NOT NULL,
    question_id CHAR(26) NOT NULL DEFAULT '',
    answer_id CHAR(26) NOT NULL DEFAULT '',
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'sent', 'answered', 'failed', 'stopped')),
    claude_uuid TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    sent_at DATETIME,
    answered_at DATETIME
);
CREATE TABLE IF NOT EXISTS module (
    id CHAR(26) PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    vendor TEXT NOT NULL DEFAULT '',
    plugin TEXT NOT NULL DEFAULT '',
    root TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    icon TEXT NOT NULL DEFAULT '',
    version TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uidx_module_name ON module(name);
CREATE TABLE IF NOT EXISTS permission_policy (
    id CHAR(26) PRIMARY KEY NOT NULL,
    subject_kind TEXT NOT NULL CHECK (subject_kind IN ('role', 'user')),
    subject TEXT NOT NULL,
    path TEXT NOT NULL,
    effect TEXT NOT NULL CHECK (effect IN ('allow', 'deny')),
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS project (
    id CHAR(26) PRIMARY KEY NOT NULL,
    folder TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    source_url TEXT NOT NULL DEFAULT '',
    branch TEXT NOT NULL DEFAULT '',
    allow TEXT NOT NULL DEFAULT '[]',
    commands TEXT NOT NULL DEFAULT '{}',
    sources TEXT NOT NULL DEFAULT '[]',
    job_allow TEXT NOT NULL DEFAULT '{}',
    created_at DATETIME,
    updated_at DATETIME,
    shallow BOOLEAN NOT NULL DEFAULT 0,
    sidebar_hidden BOOLEAN NOT NULL DEFAULT 0,
    workspace_id TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS "run" (
    id CHAR(26) PRIMARY KEY NOT NULL,
    folder TEXT NOT NULL,
    job TEXT NOT NULL,
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT 'running' CHECK (state IN ('queued', 'running', 'ok', 'failed', 'stopped', 'killed')),
    exit_code INTEGER NOT NULL DEFAULT 0,
    forced INTEGER NOT NULL DEFAULT 0,
    scheduled INTEGER NOT NULL DEFAULT 0,
    term_cols INTEGER NOT NULL DEFAULT 120,
    term_rows INTEGER NOT NULL DEFAULT 30,
    cast_path TEXT NOT NULL DEFAULT '',
    reason TEXT NOT NULL DEFAULT '',
    started_at DATETIME,
    finished_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME,
    dir TEXT NOT NULL DEFAULT '',
    args TEXT NOT NULL DEFAULT '[]',
    target TEXT NOT NULL DEFAULT '',
    batch_id CHAR(26) NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    parent_id CHAR(26) NOT NULL DEFAULT '',
    parent_kind TEXT NOT NULL DEFAULT '',
    claude_session CHAR(26) NOT NULL DEFAULT '',
    workspace_id CHAR(26) NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS run_summary (
    run_id CHAR(26) PRIMARY KEY NOT NULL,
    summary TEXT NOT NULL,
    user_name TEXT NOT NULL,
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS schedule (
    id CHAR(26) PRIMARY KEY NOT NULL,
    folder TEXT NOT NULL,
    job TEXT NOT NULL,
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    expression TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    last_run_at DATETIME,
    next_run_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME,
    source TEXT NOT NULL DEFAULT '',
    target TEXT NOT NULL DEFAULT '',
    args TEXT NOT NULL DEFAULT '[]',
    triage INTEGER NOT NULL DEFAULT 0,
    workflow_id CHAR(26) NOT NULL DEFAULT '',
    workspace_id CHAR(26) NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS secret (
    id CHAR(26) PRIMARY KEY NOT NULL,
    scope TEXT NOT NULL,
    name TEXT NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME,
    is_secret INTEGER NOT NULL DEFAULT 1,
    workspace_id CHAR(26) NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS secret_read (
    id CHAR(26) PRIMARY KEY NOT NULL,
    secret_id CHAR(26) NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    run_id CHAR(26) NOT NULL,
    folder TEXT NOT NULL DEFAULT '',
    dir TEXT NOT NULL DEFAULT '',
    job TEXT NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS setting (
    name TEXT PRIMARY KEY NOT NULL,
    value TEXT NOT NULL DEFAULT '',
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS sidebar (
    id CHAR(26) PRIMARY KEY NOT NULL,
    kind TEXT NOT NULL DEFAULT 'view',
    href TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    icon TEXT NOT NULL DEFAULT '',
    position INTEGER NOT NULL DEFAULT 0,
    hidden BOOLEAN NOT NULL DEFAULT 0,
    rule TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS thread (
    id CHAR(26) PRIMARY KEY NOT NULL,
    workspace_id CHAR(26) NOT NULL DEFAULT '',
    project_id CHAR(26) NOT NULL DEFAULT '',
    folder TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL DEFAULT 'note' CHECK (kind IN ('note', 'prompt', 'chat', 'run', 'workflow')),
    title TEXT NOT NULL DEFAULT '',
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    agent TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT '' CHECK (state IN ('', 'open', 'working', 'done', 'failed')),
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
CREATE TABLE IF NOT EXISTS thread_artifact (
    thread_id CHAR(26) NOT NULL,
    comment_id CHAR(26) NOT NULL DEFAULT '',
    path TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (thread_id, path)
);
CREATE TABLE IF NOT EXISTS thread_participant (
    thread_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    user_name TEXT NOT NULL DEFAULT '',
    last_read_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (thread_id, user_id)
);
CREATE TABLE IF NOT EXISTS tool (
    name TEXT PRIMARY KEY NOT NULL,
    category TEXT NOT NULL,
    version TEXT NOT NULL DEFAULT '',
    path TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS user (
    id CHAR(26) PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'viewer' CHECK (role IN ('admin', 'runner', 'viewer')),
    folders TEXT NOT NULL DEFAULT '[]',
    created_at DATETIME,
    updated_at DATETIME,
    admin BOOLEAN NOT NULL DEFAULT 0,
    mcp BOOLEAN NOT NULL DEFAULT 0,
    agent_reply BOOLEAN NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS user_agent_profile (
    user_id CHAR(26) PRIMARY KEY NOT NULL,
    harness TEXT NOT NULL DEFAULT 'claude' CHECK (harness IN ('claude', 'pi', 'opencode', 'herdr')),
    provider TEXT NOT NULL DEFAULT '' CHECK (provider IN ('', 'anthropic', 'openrouter', 'openai')),
    base_url TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    default_agent BOOLEAN NOT NULL DEFAULT 0,
    system_prompt TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS user_auth_password (
    id CHAR(26) PRIMARY KEY NOT NULL,
    user_id CHAR(26) NOT NULL,
    hash TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT 'password' CHECK (kind IN ('password', 'backup')),
    used_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS user_auth_token (
    id CHAR(26) PRIMARY KEY NOT NULL,
    user_id CHAR(26) NOT NULL,
    name TEXT NOT NULL,
    hash TEXT NOT NULL,
    used_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME,
    expires_at DATETIME,
    kind TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS user_email (
    id CHAR(26) PRIMARY KEY NOT NULL,
    user_id CHAR(26) NOT NULL,
    email TEXT NOT NULL,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS user_session (
    id CHAR(26) PRIMARY KEY NOT NULL,
    user_id CHAR(26) NOT NULL,
    hash TEXT NOT NULL,
    expires_at DATETIME,
    used_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE TABLE IF NOT EXISTS user_setting (
    user_id CHAR(26) NOT NULL,
    name TEXT NOT NULL,
    value TEXT NOT NULL DEFAULT '',
    updated_at DATETIME,
    PRIMARY KEY (user_id, name)
);
CREATE TABLE IF NOT EXISTS user_sidebar (
    user_id CHAR(26) NOT NULL,
    href TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    hidden BOOLEAN NOT NULL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME,
    PRIMARY KEY (user_id, href)
);
CREATE TABLE IF NOT EXISTS workflow (
    id CHAR(26) PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME,
    description TEXT NOT NULL DEFAULT '',
    prompt TEXT NOT NULL DEFAULT '',
    prompt_folder TEXT NOT NULL DEFAULT '',
    run_as_user_id TEXT NOT NULL DEFAULT '',
    runs_over TEXT NOT NULL DEFAULT '',
    sidebar_hidden BOOLEAN NOT NULL DEFAULT 0,
    workspace_id CHAR(26) NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS workflow_run (
    id CHAR(26) PRIMARY KEY NOT NULL,
    workflow_id CHAR(26) NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT 'running' CHECK (state IN ('running', 'ok', 'failed', 'stopped')),
    message TEXT NOT NULL DEFAULT '',
    started_at DATETIME,
    finished_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME,
    input TEXT NOT NULL DEFAULT '',
    answer TEXT NOT NULL DEFAULT '',
    workspace_id CHAR(26) NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS "workflow_run_step" (
    id CHAR(26) PRIMARY KEY NOT NULL,
    workflow_run_id CHAR(26) NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    folder TEXT NOT NULL,
    job TEXT NOT NULL,
    run_id CHAR(26) NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'running', 'ok', 'failed', 'stopped', 'killed', 'skipped')),
    created_at DATETIME,
    updated_at DATETIME,
    prompt TEXT NOT NULL DEFAULT '',
    answer TEXT NOT NULL DEFAULT '',
    workflow_ref CHAR(26) NOT NULL DEFAULT '',
    workflow_run_ref CHAR(26) NOT NULL DEFAULT '',
    kind TEXT NOT NULL DEFAULT 'job' CHECK (kind IN ('job', 'workflow', 'prompt', 'summary', 'check')),
    markers TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS "workflow_step" (
    id CHAR(26) PRIMARY KEY NOT NULL,
    workflow_id CHAR(26) NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    folder TEXT NOT NULL,
    job TEXT NOT NULL,
    disabled BOOLEAN NOT NULL DEFAULT 0,
    prompt TEXT NOT NULL DEFAULT '',
    dir TEXT NOT NULL DEFAULT '',
    workflow_ref CHAR(26) NOT NULL DEFAULT '',
    target TEXT NOT NULL DEFAULT '',
    args TEXT NOT NULL DEFAULT '[]',
    kind TEXT NOT NULL DEFAULT 'job' CHECK (kind IN ('job', 'workflow', 'prompt', 'summary', 'check')),
    markers TEXT NOT NULL DEFAULT '',
    tries INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS workspace (
    id CHAR(26) PRIMARY KEY NOT NULL,
    folder TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME,
    home_project_id CHAR(26) NOT NULL DEFAULT '',
    home_url TEXT NOT NULL DEFAULT '',
    home_branch TEXT NOT NULL DEFAULT '',
    hours TEXT NOT NULL DEFAULT '',
    shallow BOOLEAN NOT NULL DEFAULT 0,
    sidebar_limit INTEGER NOT NULL DEFAULT 0,
    sort INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_artifact_folder_job ON artifact(folder, job);
CREATE INDEX IF NOT EXISTS idx_artifact_path ON artifact(path);
CREATE INDEX IF NOT EXISTS idx_artifact_run_id ON artifact(run_id);
CREATE INDEX IF NOT EXISTS idx_artifact_workspace ON artifact(workspace_id, created_at);
CREATE INDEX IF NOT EXISTS idx_comment_audio ON comment(audio_path);
CREATE INDEX IF NOT EXISTS idx_comment_event_comment ON comment_event(comment_id, question_id, run_id, seq);
CREATE INDEX IF NOT EXISTS idx_comment_run ON comment(run_id);
CREATE INDEX IF NOT EXISTS idx_comment_thread ON comment(thread_id, id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_env_file_folder_path ON env_file(folder, path);
CREATE UNIQUE INDEX IF NOT EXISTS idx_host_address ON host(address);
CREATE INDEX IF NOT EXISTS idx_live_session_state ON live_session(state, idle_at);
CREATE INDEX IF NOT EXISTS idx_live_turn_thread ON live_turn(thread_id, state, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_permission_policy_subject_path ON permission_policy(subject_kind, subject, path);
CREATE UNIQUE INDEX IF NOT EXISTS idx_project_folder ON project(folder);
CREATE INDEX IF NOT EXISTS idx_run_batch ON run(batch_id);
CREATE INDEX IF NOT EXISTS idx_run_folder_job ON run(folder, job);
CREATE INDEX IF NOT EXISTS idx_run_parent ON run(parent_id, started_at, id);
CREATE INDEX IF NOT EXISTS idx_run_started_at ON run(started_at);
CREATE INDEX IF NOT EXISTS idx_run_state ON run(state);
CREATE INDEX IF NOT EXISTS idx_run_workspace_started ON run(workspace_id, started_at);
CREATE INDEX IF NOT EXISTS idx_schedule_folder_job ON schedule(folder, job);
CREATE INDEX IF NOT EXISTS idx_schedule_next_run_at ON schedule(enabled, next_run_at);
CREATE INDEX IF NOT EXISTS idx_schedule_workspace ON schedule(workspace_id, next_run_at);
CREATE INDEX IF NOT EXISTS idx_secret_read_run ON secret_read(run_id);
CREATE INDEX IF NOT EXISTS idx_secret_read_secret ON secret_read(secret_id, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_secret_scope_name ON secret(scope, name);
CREATE INDEX IF NOT EXISTS idx_secret_workspace_id ON secret(workspace_id);
CREATE INDEX IF NOT EXISTS idx_sidebar_position ON sidebar(position);
CREATE INDEX IF NOT EXISTS idx_thread_about_run ON thread(about_run_id);
CREATE INDEX IF NOT EXISTS idx_thread_about_workflow_run ON thread(about_workflow_run_id);
CREATE INDEX IF NOT EXISTS idx_thread_artifact_comment ON thread_artifact(comment_id);
CREATE INDEX IF NOT EXISTS idx_thread_deleted ON thread(deleted_at);
CREATE INDEX IF NOT EXISTS idx_thread_origin ON thread(origin);
CREATE INDEX IF NOT EXISTS idx_thread_participant_user ON thread_participant(user_id);
CREATE INDEX IF NOT EXISTS idx_thread_project ON thread(project_id);
CREATE INDEX IF NOT EXISTS idx_thread_run ON thread(run_id);
CREATE INDEX IF NOT EXISTS idx_thread_state ON thread(state);
CREATE INDEX IF NOT EXISTS idx_thread_workspace ON thread(workspace_id, folder);
CREATE INDEX IF NOT EXISTS idx_user_agent_profile_default ON user_agent_profile(default_agent);
CREATE INDEX IF NOT EXISTS idx_user_auth_password_user_id ON user_auth_password(user_id, kind);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_auth_token_hash ON user_auth_token(hash);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_auth_token_user_kind_name ON user_auth_token(user_id, kind, name);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_email_email ON user_email(email);
CREATE INDEX IF NOT EXISTS idx_user_email_user_id ON user_email(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_name ON user(name);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_session_hash ON user_session(hash);
CREATE INDEX IF NOT EXISTS idx_user_session_user_id ON user_session(user_id);
CREATE INDEX IF NOT EXISTS idx_user_sidebar_position ON user_sidebar(user_id, position);
CREATE INDEX IF NOT EXISTS idx_workflow_name ON workflow(name);
CREATE INDEX IF NOT EXISTS idx_workflow_run_state ON workflow_run(state);
CREATE INDEX IF NOT EXISTS idx_workflow_run_step_run ON workflow_run_step(workflow_run_id, position);
CREATE INDEX IF NOT EXISTS idx_workflow_run_workflow ON workflow_run(workflow_id, started_at);
CREATE INDEX IF NOT EXISTS idx_workflow_run_workspace ON workflow_run(workspace_id, started_at);
CREATE INDEX IF NOT EXISTS idx_workflow_step_workflow ON workflow_step(workflow_id, position);
CREATE INDEX IF NOT EXISTS idx_workflow_workspace ON workflow(workspace_id, name);
CREATE UNIQUE INDEX IF NOT EXISTS idx_workspace_folder ON workspace(folder);
CREATE UNIQUE INDEX IF NOT EXISTS uidx_comment_event_seq ON comment_event(run_id, seq);
CREATE UNIQUE INDEX IF NOT EXISTS uidx_sidebar_href ON sidebar(href);

-- The roles start with what they could do before there were policies: a runner
-- runs jobs, and both read and write notes, workflows and schedules of their
-- own; the admin role allows everything and holds no entries. claude writes the
-- board and the prompts. The unique index over subject and path makes a second
-- run a no-op.
INSERT OR IGNORE INTO permission_policy (id, subject_kind, subject, path, effect, created_at) VALUES
    (lower(hex(randomblob(13))), 'role', 'runner', 'run', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'note/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'note/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'note/delete', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'workflow/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'workflow/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'workflow/delete', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'schedule/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'schedule/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'schedule/delete', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'artifact/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'artifact/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'runner', 'inventory/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'note/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'note/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'note/delete', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'workflow/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'workflow/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'workflow/delete', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'schedule/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'schedule/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'schedule/delete', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'artifact/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'role', 'viewer', 'inventory/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'user', 'claude', 'note/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'user', 'claude', 'note/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'user', 'claude', 'prompt/view', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'user', 'claude', 'prompt/edit', 'allow', CURRENT_TIMESTAMP),
    (lower(hex(randomblob(13))), 'user', 'claude', 'run', 'allow', CURRENT_TIMESTAMP);

CREATE TABLE IF NOT EXISTS model_resource (
    id CHAR(26) PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    provider TEXT NOT NULL CHECK (provider IN ('anthropic', 'openrouter', 'openai', 'openapi')),
    base_url TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    default_resource BOOLEAN NOT NULL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uidx_model_resource_name ON model_resource(name);
CREATE TABLE IF NOT EXISTS harness_model (
    id CHAR(26) PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    harness TEXT NOT NULL DEFAULT 'claude' CHECK (harness IN ('claude', 'pi', 'opencode', 'herdr')),
    model_id CHAR(26) NOT NULL DEFAULT '',
    default_combo BOOLEAN NOT NULL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS uidx_harness_model_name ON harness_model(name);
ALTER TABLE user_agent_profile ADD COLUMN combo_id CHAR(26) NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_user_agent_profile_combo_id ON user_agent_profile(combo_id);

CREATE TABLE harness_model_next (
    id CHAR(26) PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    harness TEXT NOT NULL DEFAULT 'claude',
    model_id CHAR(26) NOT NULL DEFAULT '',
    default_combo BOOLEAN NOT NULL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME
);
INSERT INTO harness_model_next (id, name, harness, model_id, default_combo, created_at, updated_at)
    SELECT id, name, harness, model_id, default_combo, created_at, updated_at FROM harness_model;
DROP TABLE harness_model;
ALTER TABLE harness_model_next RENAME TO harness_model;
CREATE UNIQUE INDEX IF NOT EXISTS uidx_harness_model_name ON harness_model(name);

CREATE TABLE IF NOT EXISTS harness_def (
    id TEXT PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    command TEXT NOT NULL DEFAULT '',
    args TEXT NOT NULL DEFAULT '[]',
    install TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    sort INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME
);
INSERT OR IGNORE INTO harness_def (id, name, command, args, install, description, sort, created_at, updated_at) VALUES
    ('claude', 'Claude Code', 'claude', '[]', 'npm install -g @anthropic-ai/claude-code', 'Anthropic Claude Code CLI', 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('opencode', 'opencode', 'opencode', '["run", "{prompt}"]', 'npm install -g opencode-ai', 'opencode CLI', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('pi', 'PI', 'pi', '["-p", "{prompt}"]', 'npm install -g @mariozechner/pi-coding-agent', 'PI coding agent CLI', 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('herdr', 'herdr', 'herdr', '["{prompt}"]', '', 'herdr CLI; set its install and run definition here', 3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
ALTER TABLE harness_def ADD COLUMN start_args TEXT NOT NULL DEFAULT '[]';
ALTER TABLE harness_def ADD COLUMN resume_args TEXT NOT NULL DEFAULT '[]';
ALTER TABLE harness_def ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1;
UPDATE harness_def SET args = '["\u002d\u002ddangerously-skip-permissions"]', start_args = '["\u002d\u002dsession-id", "{session}"]', resume_args = '["\u002d\u002dresume", "{session}"]' WHERE id = 'claude' AND args = '[]' AND start_args = '[]' AND resume_args = '[]';
UPDATE harness_def SET args = '["run", "\u002d\u002dauto", "\u002d\u002dformat", "json", "{prompt}"]', start_args = '["\u002d\u002dtitle", "{thread}"]', resume_args = '["\u002d\u002dsession", "{session}"]' WHERE id = 'opencode' AND args = '["run", "{prompt}"]' AND start_args = '[]' AND resume_args = '[]';
UPDATE harness_def SET args = '["-p", "\u002d\u002dapprove", "{prompt}"]', start_args = '["\u002d\u002dsession-id", "{session}"]', resume_args = '["\u002d\u002dsession-id", "{session}"]' WHERE id = 'pi' AND args = '["-p", "{prompt}"]' AND start_args = '[]' AND resume_args = '[]';
UPDATE harness_def SET args = '["\u002d\u002dallow-all-unsafe", "{prompt}"]', start_args = '["\u002d\u002dsession", "{session}"]', resume_args = '["\u002d\u002dsession", "{session}"]' WHERE id = 'herdr' AND args = '["{prompt}"]' AND start_args = '[]' AND resume_args = '[]';

CREATE TABLE user_agent_profile_next (
    user_id CHAR(26) PRIMARY KEY NOT NULL,
    harness TEXT NOT NULL DEFAULT 'claude',
    model_id CHAR(26) NOT NULL DEFAULT '',
    default_agent BOOLEAN NOT NULL DEFAULT 0,
    system_prompt TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME
);
INSERT INTO user_agent_profile_next (user_id, harness, model_id, default_agent, system_prompt, created_at, updated_at)
    SELECT p.user_id,
           CASE WHEN h.id IS NOT NULL THEN h.harness ELSE p.harness END,
           CASE WHEN h.id IS NOT NULL THEN h.model_id ELSE '' END,
           p.default_agent, p.system_prompt, p.created_at, p.updated_at
    FROM user_agent_profile p
    LEFT JOIN harness_model h ON h.id = p.combo_id;
DROP TABLE user_agent_profile;
ALTER TABLE user_agent_profile_next RENAME TO user_agent_profile;
CREATE INDEX IF NOT EXISTS idx_user_agent_profile_default ON user_agent_profile(default_agent);
CREATE INDEX IF NOT EXISTS idx_user_agent_profile_model_id ON user_agent_profile(model_id);
DROP TABLE IF EXISTS harness_model;
