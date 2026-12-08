-- ask_symbol_edge: the name a document's symbol reaches, before it resolves to an id
CREATE TABLE IF NOT EXISTS ask_symbol_edge (
    from_name TEXT NOT NULL,
    to_name TEXT NOT NULL,
    kind TEXT NOT NULL,
    doc_id INTEGER NOT NULL REFERENCES ask_doc(id) ON DELETE CASCADE,
    PRIMARY KEY (from_name, to_name, kind, doc_id)
);
