-- The ask index tables, flattened from the migrations that accumulated them.

CREATE TABLE IF NOT EXISTS ask_doc (
    id INTEGER PRIMARY KEY,
    path TEXT NOT NULL UNIQUE,
    hash TEXT NOT NULL,
    chunker INTEGER NOT NULL,
    ingested_at TEXT NOT NULL,
    root_id INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS ask_root (
    id INTEGER PRIMARY KEY,
    workspace TEXT NOT NULL,
    project TEXT NOT NULL DEFAULT '',
    path TEXT NOT NULL UNIQUE
);
CREATE TABLE IF NOT EXISTS ask_chunk (
    id INTEGER PRIMARY KEY,
    doc_id INTEGER NOT NULL REFERENCES ask_doc(id) ON DELETE CASCADE,
    ordinal INTEGER NOT NULL,
    text TEXT NOT NULL,
    start INTEGER NOT NULL,
    end INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS ask_chunk_vec (
    chunk_id INTEGER PRIMARY KEY REFERENCES ask_chunk(id) ON DELETE CASCADE,
    vec BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS ask_symbol (
    id INTEGER PRIMARY KEY,
    doc_id INTEGER NOT NULL REFERENCES ask_doc(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    line INTEGER NOT NULL,
    signature TEXT NOT NULL DEFAULT '',
    parent TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS ask_symbol_edge (
    from_name TEXT NOT NULL,
    to_name TEXT NOT NULL,
    kind TEXT NOT NULL,
    doc_id INTEGER NOT NULL REFERENCES ask_doc(id) ON DELETE CASCADE,
    PRIMARY KEY (from_name, to_name, kind, doc_id)
);
CREATE TABLE IF NOT EXISTS ask_symbol_ref (
    from_id INTEGER NOT NULL REFERENCES ask_symbol(id) ON DELETE CASCADE,
    to_id INTEGER NOT NULL REFERENCES ask_symbol(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    PRIMARY KEY (from_id, to_id, kind)
);
CREATE INDEX IF NOT EXISTS ask_chunk_doc ON ask_chunk(doc_id);
CREATE INDEX IF NOT EXISTS ask_doc_root ON ask_doc(root_id);
CREATE INDEX IF NOT EXISTS ask_symbol_doc ON ask_symbol(doc_id);
CREATE INDEX IF NOT EXISTS ask_symbol_name ON ask_symbol(name);
