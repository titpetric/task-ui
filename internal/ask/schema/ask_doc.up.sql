-- ask_doc: one file an ask index read, its content hash and the chunker that cut it
CREATE TABLE IF NOT EXISTS ask_doc (
    id INTEGER PRIMARY KEY,
    path TEXT NOT NULL UNIQUE,
    hash TEXT NOT NULL,
    chunker INTEGER NOT NULL,
    ingested_at TEXT NOT NULL
);
