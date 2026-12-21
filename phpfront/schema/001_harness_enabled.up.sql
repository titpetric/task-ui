CREATE TABLE IF NOT EXISTS harness_def_next (
    id TEXT PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    command TEXT NOT NULL DEFAULT '',
    args TEXT NOT NULL DEFAULT '[]',
    install TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    sort INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME,
    start_args TEXT NOT NULL DEFAULT '[]',
    resume_args TEXT NOT NULL DEFAULT '[]',
    enabled INTEGER NOT NULL DEFAULT 1
);
INSERT INTO harness_def_next (id, name, command, args, install, description, sort, created_at, updated_at, start_args, resume_args, enabled)
    SELECT id, name, command, args, install, description, sort, created_at, updated_at, start_args, resume_args, 1 FROM harness_def;
DROP TABLE harness_def;
ALTER TABLE harness_def_next RENAME TO harness_def;
