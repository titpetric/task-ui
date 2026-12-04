-- thread_artifact: a file a thread or one of its comments leaves in the
-- artifact tree, such as a recording or the transcript it was read as.
CREATE TABLE IF NOT EXISTS thread_artifact (
    thread_id CHAR(26) NOT NULL,
    comment_id CHAR(26) NOT NULL DEFAULT '',
    path TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (thread_id, path)
);

CREATE INDEX IF NOT EXISTS idx_thread_artifact_comment ON thread_artifact(comment_id);
