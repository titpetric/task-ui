package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/storage"
)

// agentPromptLimit bounds the system prompt, in bytes.
const agentPromptLimit = 32768

// agentRequest changes an agent user's profile: the harness, the endpoint
// it talks to and the system prompt, and the key the endpoint takes.
type agentRequest struct {
	Harness      string  `json:"harness"`
	Provider     string  `json:"provider"`
	BaseURL      string  `json:"base_url"`
	Model        string  `json:"model"`
	ComboID      string  `json:"combo_id"`
	SystemPrompt string  `json:"system_prompt"`
	Default      *bool   `json:"default_agent,omitempty"`
	APIKey       *string `json:"api_key,omitempty"`
	ClearKey     bool    `json:"clear_key,omitempty"`
}

// agentView is a profile as a page reads it: the key is set or not, never
// its value.
type agentView struct {
	Harness      string `json:"harness"`
	Provider     string `json:"provider"`
	BaseURL      string `json:"base_url"`
	Model        string `json:"model"`
	ComboID      string `json:"combo_id"`
	SystemPrompt string `json:"system_prompt"`
	DefaultAgent bool   `json:"default_agent"`
	HasKey       bool   `json:"has_key"`
}

// apply writes the request onto a profile and refuses what a run cannot take.
func (req *agentRequest) apply(profile *model.UserAgentProfile, user *model.User) error {
	profile.Harness = strings.TrimSpace(req.Harness)
	if profile.Harness == "" {
		profile.Harness = "claude"
	}
	profile.Provider = strings.TrimSpace(req.Provider)
	profile.BaseURL = strings.TrimSpace(req.BaseURL)
	profile.Model = strings.TrimSpace(req.Model)
	profile.ComboID = strings.TrimSpace(req.ComboID)
	profile.SystemPrompt = strings.TrimSpace(req.SystemPrompt)
	if len(profile.SystemPrompt) > agentPromptLimit {
		return errors.New("the system prompt is too long")
	}
	if profile.Provider != "" && profile.BaseURL != "" {
		u, err := url.Parse(profile.BaseURL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return errors.New("the base URL needs a scheme and a host")
		}
	}
	if req.Default != nil {
		if *req.Default && !(user.AgentReply && user.Mcp) {
			return errors.New("only an agent user is the default agent")
		}
		profile.DefaultAgent = *req.Default
	}
	return nil
}

// agentUser loads the user a route names, and refuses a reader without user/view.
func (h *Handlers) agentUser(w http.ResponseWriter, r *http.Request) (*model.User, bool) {
	user, err := h.opts.Users.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return nil, false
	}
	reader := access.UserFrom(r.Context())
	if reader == nil || (reader.ID != user.ID && !h.require(w, r, "user/view")) {
		return nil, false
	}
	return user, true
}

// getAgent returns a user's profile, a fresh one when they have none.
func (h *Handlers) getAgent(w http.ResponseWriter, r *http.Request) {
	user, ok := h.agentUser(w, r)
	if !ok {
		return
	}
	view, err := h.agentView(r.Context(), user.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// putAgent writes a user's profile, and the key when the request names
// one. Takes user/edit.
func (h *Handlers) putAgent(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "user/edit") {
		return
	}
	if h.opts.Agents == nil {
		fail(w, http.StatusNotFound, "agent profiles aren't available on this instance")
		return
	}
	user, err := h.opts.Users.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	var req agentRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	profile, err := h.agentProfile(r.Context(), user.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	if err := req.apply(profile, user); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.opts.Agents.Set(r.Context(), profile); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	switch {
	case req.ClearKey:
		if err := h.setAgentKey(r.Context(), user.ID, ""); err != nil {
			failErr(w, err)
			return
		}
	case req.APIKey != nil && strings.TrimSpace(*req.APIKey) != "":
		if err := h.setAgentKey(r.Context(), user.ID, *req.APIKey); err != nil {
			failErr(w, err)
			return
		}
	}
	view, err := h.agentView(r.Context(), user.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// agentProfile returns a user's profile, a fresh one when they have none.
func (h *Handlers) agentProfile(ctx context.Context, userID string) (*model.UserAgentProfile, error) {
	profile, err := h.opts.Agents.Get(ctx, userID)
	if errors.Is(err, storage.ErrNotFound) {
		return &model.UserAgentProfile{UserID: userID, Harness: "claude"}, nil
	}
	return profile, err
}

// agentView reads a profile and whether its key is set.
func (h *Handlers) agentView(ctx context.Context, userID string) (*agentView, error) {
	profile, err := h.agentProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	resourceID := ""
	if profile.ComboID != "" && h.opts.Agents != nil {
		_, endpoint, err := h.opts.Agents.Effective(ctx, userID)
		if err != nil {
			return nil, err
		}
		resourceID = endpoint.ResourceID
	}
	var key *model.Secret
	if resourceID != "" {
		key, err = h.modelResourceKey(ctx, resourceID)
	} else {
		key, err = h.agentKey(ctx, userID)
	}
	if err != nil {
		return nil, err
	}
	return &agentView{
		Harness:      profile.Harness,
		Provider:     profile.Provider,
		BaseURL:      profile.BaseURL,
		Model:        profile.Model,
		ComboID:      profile.ComboID,
		SystemPrompt: profile.SystemPrompt,
		DefaultAgent: profile.DefaultAgent,
		HasKey:       key != nil,
	}, nil
}

// setAgentDefault marks a user the default agent, or clears it; a user
// without a profile gets one only when the flag turns on.
func (h *Handlers) setAgentDefault(ctx context.Context, userID string, on bool) error {
	profile, err := h.opts.Agents.Get(ctx, userID)
	if errors.Is(err, storage.ErrNotFound) {
		if !on {
			return nil
		}
		profile = &model.UserAgentProfile{UserID: userID, Harness: "claude"}
	} else if err != nil {
		return err
	}
	if profile.DefaultAgent == on {
		return nil
	}
	profile.DefaultAgent = on
	return h.opts.Agents.Set(ctx, profile)
}

// agentKey returns the user's endpoint key, nil when none is set.
func (h *Handlers) agentKey(ctx context.Context, userID string) (*model.Secret, error) {
	if h.opts.Secrets == nil {
		return nil, nil
	}
	key, err := h.opts.Secrets.Get(ctx, model.Secret{Scope: integration.AgentScope(userID), Name: integration.AgentKeyName})
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil
	}
	return key, err
}

// setAgentKey writes the user's endpoint key, or removes it when empty.
func (h *Handlers) setAgentKey(ctx context.Context, userID, key string) error {
	if h.opts.Secrets == nil {
		return fmt.Errorf("secrets aren't available on this instance")
	}
	key = strings.TrimSpace(key)
	existing, err := h.agentKey(ctx, userID)
	if err != nil {
		return err
	}
	if key == "" {
		if existing != nil {
			return h.opts.Secrets.Delete(ctx, existing.ID)
		}
		return nil
	}
	return h.opts.Secrets.Set(ctx, &model.Secret{Scope: integration.AgentScope(userID), Name: integration.AgentKeyName, Content: key})
}
