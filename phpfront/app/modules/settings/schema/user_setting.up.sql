-- user_setting: One user's own values, by name, such as the workspace the
-- pages open on and the agent a prompt starts as
CREATE TABLE IF NOT EXISTS user_setting (
    -- user_id is the user's own row, and a name has one value per user
    user_id CHAR(26) NOT NULL,
    -- name is the value's, such as workspace
    name TEXT NOT NULL,
    -- value is the value as the page wrote it
    value TEXT NOT NULL DEFAULT '',
    updated_at DATETIME,
    PRIMARY KEY (user_id, name)
);
