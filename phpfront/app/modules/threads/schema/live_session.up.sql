-- live_session: the Claude Code process a prompt thread keeps between replies
CREATE TABLE IF NOT EXISTS live_session (
    thread_id CHAR(26) PRIMARY KEY NOT NULL,
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    -- claude_session is the ULID of the Claude Code conversation, resumed after an idle stop.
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

CREATE INDEX IF NOT EXISTS idx_live_session_state ON live_session(state, idle_at);
