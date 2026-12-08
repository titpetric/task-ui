-- ask_symbol_ref: a symbol that reaches another, resolved across the index
CREATE TABLE IF NOT EXISTS ask_symbol_ref (
    from_id INTEGER NOT NULL REFERENCES ask_symbol(id) ON DELETE CASCADE,
    to_id INTEGER NOT NULL REFERENCES ask_symbol(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    PRIMARY KEY (from_id, to_id, kind)
);
