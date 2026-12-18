package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/agentcfg"
)

// AgentStorage keeps the agent profiles: the harness, endpoint and system
// prompt an agent user runs with, and the model resources and combos they
// point at.
type AgentStorage struct {
	db        DB
	Models    *ModelResourceStorage
	Combos    *HarnessModelStorage
	Harnesses *HarnessStorage
}

// NewAgentStorage returns the storage for db, sharing the pool with every other storage.
func NewAgentStorage(db DB) *AgentStorage {
	return &AgentStorage{db: db, Models: NewModelResourceStorage(db), Combos: NewHarnessModelStorage(db), Harnesses: NewHarnessStorage(db)}
}

// Harnesses are the agent CLIs a profile takes.
var Harnesses = agentcfg.Harnesses

// Providers are the endpoints a profile takes; the empty string is the
// instance's integrations.
var Providers = agentcfg.Providers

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
	if !harnessKnown(ctx, client(s.db), profile.Harness) {
		return fmt.Errorf("%w: harness %q", ErrAgentProfile, profile.Harness)
	}
	if !agentcfg.ValidProvider(profile.Provider) {
		return fmt.Errorf("%w: provider %q", ErrAgentProfile, profile.Provider)
	}
	if profile.ComboID != "" {
		if _, err := s.Combos.Get(ctx, profile.ComboID); err != nil {
			return fmt.Errorf("%w: no combo %s", ErrAgentProfile, profile.ComboID)
		}
	}
	now := stamp()
	return inTx(ctx, s.db, func(c conn) error {
		if profile.DefaultAgent {
			if err := c.Exec(ctx, "UPDATE user_agent_profile SET default_agent = 0, updated_at = ? WHERE user_id <> ? AND default_agent = 1", now, profile.UserID); err != nil {
				return err
			}
		}
		return c.Exec(ctx, `INSERT INTO user_agent_profile (user_id, harness, provider, base_url, model, combo_id, default_agent, system_prompt, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(user_id) DO UPDATE SET harness = excluded.harness, provider = excluded.provider, base_url = excluded.base_url, model = excluded.model, combo_id = excluded.combo_id, default_agent = excluded.default_agent, system_prompt = excluded.system_prompt, updated_at = excluded.updated_at`,
			profile.UserID, profile.Harness, profile.Provider, profile.BaseURL, profile.Model, profile.ComboID, profile.DefaultAgent, profile.SystemPrompt, now, now)
	})
}

// Effective returns a profile and the harness and endpoint it resolves to: its
// combo and model resource when it names one, its inline fields otherwise.
func (s *AgentStorage) Effective(ctx context.Context, userID string) (*model.UserAgentProfile, *agentcfg.Endpoint, error) {
	profile, err := s.Get(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	endpoint := &agentcfg.Endpoint{Harness: profile.Harness, Provider: profile.Provider, BaseURL: profile.BaseURL, Model: profile.Model}
	if profile.ComboID == "" {
		return profile, endpoint, nil
	}
	combo, err := s.Combos.Get(ctx, profile.ComboID)
	if err != nil {
		return profile, nil, err
	}
	endpoint.Harness = combo.Harness
	if combo.ModelID == "" {
		endpoint.Provider, endpoint.BaseURL, endpoint.Model, endpoint.ResourceID = "", "", "", ""
		return profile, endpoint, nil
	}
	resource, err := s.Models.Get(ctx, combo.ModelID)
	if err != nil {
		return profile, nil, err
	}
	endpoint.Provider = resource.Provider
	endpoint.BaseURL = resource.BaseURL
	endpoint.Model = resource.Model
	endpoint.ResourceID = resource.ID
	return profile, endpoint, nil
}

// Delete removes a user's profile; a user without one keeps none.
func (s *AgentStorage) Delete(ctx context.Context, userID string) error {
	return client(s.db).Exec(ctx, "DELETE FROM user_agent_profile WHERE user_id = ?", userID)
}
