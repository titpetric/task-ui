-- user_sidebar: One user's order of the sidebar and what the user hides,
-- over the instance's row for the same link
CREATE TABLE IF NOT EXISTS user_sidebar (
    -- user_id is the user's own row, and a link has one row per user
    user_id CHAR(26) NOT NULL,
    -- href is the sidebar link the row moves, and names the instance row
    href TEXT NOT NULL,
    -- position orders the reader's block, lowest first
    position INTEGER NOT NULL DEFAULT 0,
    -- hidden leaves the item out for this user alone
    hidden BOOLEAN NOT NULL DEFAULT 0,
    created_at DATETIME,
    updated_at DATETIME,
    PRIMARY KEY (user_id, href)
);

CREATE INDEX IF NOT EXISTS idx_user_sidebar_position ON user_sidebar(user_id, position);
