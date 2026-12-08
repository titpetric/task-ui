-- ask_chunk: a document cut into the units a question is answered from
CREATE TABLE IF NOT EXISTS ask_chunk (
    id INTEGER PRIMARY KEY,
    doc_id INTEGER NOT NULL REFERENCES ask_doc(id) ON DELETE CASCADE,
    ordinal INTEGER NOT NULL,
    text TEXT NOT NULL,
    start INTEGER NOT NULL,
    end INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS ask_chunk_doc ON ask_chunk(doc_id);
