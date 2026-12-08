-- ask_symbol: a declaration a document holds, with the class that owns it
CREATE TABLE IF NOT EXISTS ask_symbol (
    id INTEGER PRIMARY KEY,
    doc_id INTEGER NOT NULL REFERENCES ask_doc(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    line INTEGER NOT NULL,
    signature TEXT NOT NULL DEFAULT '',
    parent TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS ask_symbol_name ON ask_symbol(name);
CREATE INDEX IF NOT EXISTS ask_symbol_doc ON ask_symbol(doc_id);
