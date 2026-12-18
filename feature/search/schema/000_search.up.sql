-- The search index tables, flattened from the migrations that accumulated them.

CREATE TABLE IF NOT EXISTS search_document (
    id CHAR(26) PRIMARY KEY NOT NULL,
    kind TEXT NOT NULL DEFAULT 'doc',
    path TEXT NOT NULL UNIQUE,
    file TEXT NOT NULL DEFAULT '',
    folder_id TEXT NOT NULL DEFAULT '',
    workspace TEXT NOT NULL DEFAULT '',
    project TEXT NOT NULL DEFAULT '',
    target TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL DEFAULT '',
    dir TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    hash TEXT NOT NULL DEFAULT '',
    size INTEGER NOT NULL DEFAULT 0,
    modified_at DATETIME,
    indexed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS search_section (
    document_id CHAR(26) NOT NULL,
    ordinal INTEGER NOT NULL,
    level INTEGER NOT NULL DEFAULT 0,
    heading TEXT NOT NULL DEFAULT '',
    breadcrumb TEXT NOT NULL DEFAULT '',
    line INTEGER NOT NULL DEFAULT 1,
    body TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (document_id, ordinal)
);
CREATE TABLE IF NOT EXISTS search_term (
    document_id CHAR(26) NOT NULL,
    ordinal INTEGER NOT NULL,
    term TEXT NOT NULL,
    weight INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (document_id, ordinal, term)
);
CREATE INDEX IF NOT EXISTS idx_search_document_folder ON search_document(folder_id);
CREATE INDEX IF NOT EXISTS idx_search_document_target ON search_document(kind, target, name);
CREATE INDEX IF NOT EXISTS idx_search_term_term ON search_term(term);
