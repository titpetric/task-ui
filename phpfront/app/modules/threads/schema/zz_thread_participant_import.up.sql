-- thread_participant_import: the readers of a chat thread keep the marker
-- they had on the note.
INSERT OR IGNORE INTO thread_participant (thread_id, user_id, user_name, last_read_at, created_at)
SELECT note_id, user_id, user_name, last_read_at, created_at FROM note_participant;
