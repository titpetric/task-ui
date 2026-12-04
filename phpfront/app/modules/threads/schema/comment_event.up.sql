-- comment_event is one item of Claude's work on a comment: a status, text,
-- thinking, a tool call and its result, the init and the result. body is
-- display text, data is compact JSON for the fields a card reads.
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

CREATE UNIQUE INDEX IF NOT EXISTS uidx_comment_event_seq ON comment_event(run_id, seq);
CREATE INDEX IF NOT EXISTS idx_comment_event_comment ON comment_event(comment_id, question_id, run_id, seq);
