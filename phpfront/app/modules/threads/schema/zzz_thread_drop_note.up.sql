-- thread_zz_drop_note: threads and comments hold every note, reply and event
-- now, so the note tables go. The live session and its turns already name a
-- thread.
DROP TABLE IF EXISTS note_event;
DROP TABLE IF EXISTS note_participant;
DROP TABLE IF EXISTS note;
