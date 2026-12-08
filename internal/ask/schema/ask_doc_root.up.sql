-- ask_doc.root_id: the tree a document was read from, ask_root.id
ALTER TABLE ask_doc ADD COLUMN root_id INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS ask_doc_root ON ask_doc(root_id);
