package storage

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/titpetric/task-ui/app/model"
)

// AgentStorage keeps the agent profiles: the harness, endpoint and system
// prompt an agent user runs with.
type AgentStorage struct {
	db DB
}

// NewAgentStorage returns the storage for db, sharing the pool with every other storage.
func NewAgentStorage(db DB) *AgentStorage {
	return &AgentStorage{db: db}
}

// Harnesses are the agent CLIs a profile takes.
var Harnesses = []string{"claude", "pi", "opencode", "herdr"}

// Providers are the endpoints a profile takes; the empty string is the
// instance's integrations.
var Providers = []string{"", "anthropic", "openrouter", "openai"}

// ErrAgentProfile reports a profile task-ui does not take.
var ErrAgentProfile = errors.New("invalid agent profile")

// Get returns a user's profile, ErrNotFound for a user without one.
func (s *AgentStorage) Get(ctx context.Context, userID string) (*model.UserAgentProfile, error) {
	profile, err := client(s.db).Get[model.UserAgentProfile](ctx, "SELECT * FROM user_agent_profile WHERE user_id = ?", userID)
	return profile, notFound(err)
}

// List returns every profile, by user ID.
func (s *AgentStorage) List(ctx context.Context) ([]model.UserAgentProfile, error) {
	return client(s.db).Select[model.UserAgentProfile](ctx, "SELECT * FROM user_agent_profile ORDER BY user_id")
}

// Default returns the profile marked the default agent, ErrNotFound for no such row.
func (s *AgentStorage) Default(ctx context.Context) (*model.UserAgentProfile, error) {
	profile, err := client(s.db).Get[model.UserAgentProfile](ctx, "SELECT * FROM user_agent_profile WHERE default_agent = 1 LIMIT 1")
	return profile, notFound(err)
}

// Set writes a profile; a default profile clears the flag on the other rows.
func (s *AgentStorage) Set(ctx context.Context, profile *model.UserAgentProfile) error {
	if profile.UserID == "" {
		return fmt.Errorf("%w: a profile needs a user", ErrAgentProfile)
	}
	if !slices.Contains(Harnesses, profile.Harness) {
		return fmt.Errorf("%w: harness %q", ErrAgentProfile, profile.Harness)
	}
	if !slices.Contains(Providers, profile.Provider) {
		return fmt.Errorf("%w: provider %q", ErrAgentProfile, profile.Provider)
	}
	now := stamp()
	return inTx(ctx, s.db, func(c conn) error {
		if profile.DefaultAgent {
			if err := c.Exec(ctx, "UPDATE user_agent_profile SET default_agent = 0, updated_at = ? WHERE user_id <> ? AND default_agent = 1", now, profile.UserID); err != nil {
				return err
			}
		}
		return c.Exec(ctx, `INSERT INTO user_agent_profile (user_id, harness, provider, base_url, model, default_agent, system_prompt, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(user_id) DO UPDATE SET harness = excluded.harness, provider = excluded.provider, base_url = excluded.base_url, model = excluded.model, default_agent = excluded.default_agent, system_prompt = excluded.system_prompt, updated_at = excluded.updated_at`,
			profile.UserID, profile.Harness, profile.Provider, profile.BaseURL, profile.Model, profile.DefaultAgent, profile.SystemPrompt, now, now)
	})
}

// Delete removes a user's profile; a user without one keeps none.
func (s *AgentStorage) Delete(ctx context.Context, userID string) error {
	return client(s.db).Exec(ctx, "DELETE FROM user_agent_profile WHERE user_id = ?", userID)
}
