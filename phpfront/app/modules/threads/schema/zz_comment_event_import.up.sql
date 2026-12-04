-- comment_event_import: an event of Claude's work keeps its ID, and the
-- comment it names is the note it named.
INSERT OR IGNORE INTO comment_event (id, comment_id, run_id, question_id, seq, kind, tool_id, body, data, created_at)
SELECT id, note_id, run_id, question_id, seq, kind, tool_id, body, data, created_at FROM note_event;
