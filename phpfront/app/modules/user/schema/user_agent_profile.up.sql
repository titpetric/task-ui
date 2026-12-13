-- user_agent_profile: The harness, endpoint and system prompt an agent user
-- runs with. One row per user, written for the users whose notes start an
-- agent; the row's absence is the instance default, Claude Code with the
-- instance's integrations.
CREATE TABLE IF NOT EXISTS user_agent_profile (
    -- user_id is the agent user the profile belongs to
    user_id CHAR(26) PRIMARY KEY NOT NULL,
    -- harness is the agent CLI the user's threads run: claude, pi, opencode or herdr
    harness TEXT NOT NULL DEFAULT 'claude' CHECK (harness IN ('claude', 'pi', 'opencode', 'herdr')),
    -- provider is the endpoint the harness talks to; empty is the instance's integrations
    provider TEXT NOT NULL DEFAULT '' CHECK (provider IN ('', 'anthropic', 'openrouter', 'openai')),
    -- base_url is the endpoint's address, empty for the provider's own
    base_url TEXT NOT NULL DEFAULT '',
    -- model is the model the endpoint serves, empty for the provider's default
    model TEXT NOT NULL DEFAULT '',
    -- default_agent marks the agent a prompt starts as when it names none; one row holds it
    default_agent BOOLEAN NOT NULL DEFAULT 0,
    -- system_prompt is the agent's area of responsibility, appended to every run it answers
    system_prompt TEXT NOT NULL DEFAULT '',
    created_at DATETIME,
    updated_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_user_agent_profile_default ON user_agent_profile(default_agent);
