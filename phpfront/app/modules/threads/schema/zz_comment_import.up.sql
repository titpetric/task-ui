-- comment_import: every note becomes a comment. The opening comment of a
-- thread has the thread's ID, and a reply keeps its own and its thread's.
INSERT OR IGNORE INTO comment (id, thread_id, user_id, user_name, body, mentions, spoken, audio_path, state, run_id, agent, edited_at, created_at)
SELECT
    n.id,
    CASE WHEN n.parent_id = '' THEN n.id ELSE n.parent_id END,
    n.user_id, n.user_name, n.body, n.mentions, n.spoken, n.audio_path,
    CASE WHEN n.parent_id = '' THEN '' ELSE n.state END,
    CASE WHEN n.parent_id = '' THEN '' ELSE n.run_id END,
    n.agent, n.edited_at, n.created_at
FROM note n
WHERE NOT EXISTS (SELECT 1 FROM comment c WHERE c.id = n.id);
