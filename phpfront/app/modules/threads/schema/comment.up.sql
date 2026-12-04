-- comment: one message in a thread. The opening comment has the thread's ID,
-- so its body is the prompt or the note that started it, and every other
-- comment is a reply.
CREATE TABLE IF NOT EXISTS comment (
    id CHAR(26) PRIMARY KEY NOT NULL,
    thread_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL DEFAULT '',
    -- The users the body names with @, space separated, between spaces.
    mentions TEXT NOT NULL DEFAULT '',
    -- spoken is the transcription, and audio_path the recording it was
    -- spoken into, relative to the artifact tree.
    spoken TEXT NOT NULL DEFAULT '',
    audio_path TEXT NOT NULL DEFAULT '',
    -- state and run_id are a reply's own work; the opening comment reads the
    -- thread's.
    state TEXT NOT NULL DEFAULT '' CHECK (state IN ('', 'open', 'working', 'done', 'failed')),
    run_id CHAR(26) NOT NULL DEFAULT '',
    agent TEXT NOT NULL DEFAULT '',
    edited_at DATETIME,
    created_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_comment_thread ON comment(thread_id, id);
CREATE INDEX IF NOT EXISTS idx_comment_run ON comment(run_id);
CREATE INDEX IF NOT EXISTS idx_comment_audio ON comment(audio_path);
