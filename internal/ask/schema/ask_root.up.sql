-- ask_root: a tree an index read, named by the workspace and project it belongs to
CREATE TABLE IF NOT EXISTS ask_root (
    id INTEGER PRIMARY KEY,
    workspace TEXT NOT NULL,
    project TEXT NOT NULL DEFAULT '',
    path TEXT NOT NULL UNIQUE
);
