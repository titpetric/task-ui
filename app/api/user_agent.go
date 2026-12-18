package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/storage"
)

// agentPromptLimit bounds the system prompt, in bytes.
const agentPromptLimit = 32768

// agentRequest changes an agent user's profile: the harness, model resource and system prompt.
type agentRequest struct {
	Harness      string `json:"harness"`
	ModelID      string `json:"model_id"`
	SystemPrompt string `json:"system_prompt"`
	Default      *bool  `json:"default_agent,omitempty"`
}

// agentView is a profile as a page reads it: the key is set or not, never its value.
type agentView struct {
	Harness      string `json:"harness"`
	ModelID      string `json:"model_id"`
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
	profile.ModelID = strings.TrimSpace(req.ModelID)
	profile.SystemPrompt = strings.TrimSpace(req.SystemPrompt)
	if len(profile.SystemPrompt) > agentPromptLimit {
		return errors.New("the system prompt is too long")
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

// agentView reads a profile and whether its model resource key is set.
func (h *Handlers) agentView(ctx context.Context, userID string) (*agentView, error) {
	profile, err := h.agentProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	var key *model.Secret
	if profile.ModelID != "" {
		key, err = h.modelResourceKey(ctx, profile.ModelID)
	} else {
		key, err = nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &agentView{
		Harness:      profile.Harness,
		ModelID:      profile.ModelID,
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
