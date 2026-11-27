-- live_turn: one reply in a live thread, and the run that records its turn
CREATE TABLE IF NOT EXISTS live_turn (
    id CHAR(26) PRIMARY KEY NOT NULL,
    thread_id CHAR(26) NOT NULL,
    question_id CHAR(26) NOT NULL DEFAULT '',
    answer_id CHAR(26) NOT NULL DEFAULT '',
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'sent', 'answered', 'failed', 'stopped')),
    -- claude_uuid is what the result names, when the stream carries it.
    claude_uuid TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    sent_at DATETIME,
    answered_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_live_turn_thread ON live_turn(thread_id, state, created_at);
