-- The key store's tables, flattened from the migrations that accumulated them.

CREATE TABLE IF NOT EXISTS key_info (
    name TEXT PRIMARY KEY NOT NULL,
    purpose TEXT NOT NULL CHECK (purpose IN ('encrypt', 'ssh')),
    algo TEXT NOT NULL,
    bits INTEGER NOT NULL DEFAULT 0,
    fingerprint TEXT NOT NULL,
    scope TEXT NOT NULL DEFAULT 'instance',
    comment TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME,
    backup TEXT NOT NULL DEFAULT '',
    backup_fingerprint TEXT NOT NULL DEFAULT '',
    rotated_at DATETIME
);
CREATE TABLE IF NOT EXISTS key_read (
    id CHAR(26) PRIMARY KEY NOT NULL,
    key_name TEXT NOT NULL,
    user_name TEXT NOT NULL DEFAULT '',
    token_id TEXT NOT NULL DEFAULT '',
    via TEXT NOT NULL DEFAULT 'api' CHECK (via IN ('mcp', 'api')),
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS key_role (
    id CHAR(26) PRIMARY KEY NOT NULL,
    key_name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'runner', 'viewer')),
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS key_user (
    id CHAR(26) PRIMARY KEY NOT NULL,
    key_name TEXT NOT NULL,
    user_name TEXT NOT NULL,
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS ssh_key_policy (
    id CHAR(26) PRIMARY KEY NOT NULL,
    key_name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'runner', 'viewer')),
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS ssh_key_user (
    id CHAR(26) PRIMARY KEY NOT NULL,
    key_name TEXT NOT NULL,
    user_name TEXT NOT NULL,
    created_at DATETIME
);
CREATE TABLE IF NOT EXISTS workspace_key_grant (
    id CHAR(26) PRIMARY KEY NOT NULL,
    workspace_id CHAR(26) NOT NULL,
    key_name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT '',
    user_name TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    CHECK ((role = '') <> (user_name = ''))
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_key_info_fingerprint ON key_info(fingerprint);
CREATE INDEX IF NOT EXISTS idx_key_info_scope ON key_info(scope, purpose);
CREATE INDEX IF NOT EXISTS idx_key_read_key ON key_read(key_name, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_key_role_key_role ON key_role(key_name, role);
CREATE UNIQUE INDEX IF NOT EXISTS idx_key_user_key_user ON key_user(key_name, user_name);
CREATE UNIQUE INDEX IF NOT EXISTS idx_ssh_key_policy_key_role ON ssh_key_policy(key_name, role);
CREATE INDEX IF NOT EXISTS idx_ssh_key_policy_role ON ssh_key_policy(role);
CREATE UNIQUE INDEX IF NOT EXISTS idx_ssh_key_user_key_user ON ssh_key_user(key_name, user_name);
CREATE INDEX IF NOT EXISTS idx_ssh_key_user_user ON ssh_key_user(user_name);
CREATE UNIQUE INDEX IF NOT EXISTS idx_workspace_key_grant_key ON workspace_key_grant(workspace_id, key_name, role, user_name);
CREATE INDEX IF NOT EXISTS idx_workspace_key_grant_workspace_id ON workspace_key_grant(workspace_id);
