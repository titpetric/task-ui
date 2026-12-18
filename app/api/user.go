package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/storage"
)

// UserRequest makes a user, with a name and a password the password file
// takes, or changes what the user is: the role, MCP agent user and mention replies.
type UserRequest struct {
	// Name and Password make a new user; an edit takes the rest.
	Name     string   `json:"name,omitempty"`
	Password string   `json:"password,omitempty"`
	Folders  []string `json:"folders"`
	// Role is admin, runner or viewer. Admin and Role change what the user is;
	// absent keeps the value. MCP and AgentReply are the agent switches.
	Admin        *bool  `json:"admin,omitempty"`
	Role         string `json:"role,omitempty"`
	MCP          *bool  `json:"mcp,omitempty"`
	AgentReply   *bool  `json:"agent_reply,omitempty"`
	DefaultAgent *bool  `json:"default_agent,omitempty"`
	// Harness, ModelID and SystemPrompt update the agent profile in the same
	// request as the user flags.
	Harness      *string `json:"harness,omitempty"`
	ModelID      *string `json:"model_id,omitempty"`
	SystemPrompt *string `json:"system_prompt,omitempty"`
}

// profileFields reports whether the request carries agent profile fields.
func (req *UserRequest) profileFields() bool {
	return req.Harness != nil || req.ModelID != nil || req.SystemPrompt != nil
}

// flags reports whether the request changes what the user is.
func (req *UserRequest) flags() bool {
	return req.Admin != nil || req.Role != "" || req.MCP != nil || req.AgentReply != nil || req.DefaultAgent != nil
}

// managedElsewhere answers making or removing users when no password file is set.
const managedElsewhere = "users are managed in the password file: task-ui passwd <user> adds or resets one, removing the line removes the user; an admin sets the roles on the user's profile or with task-ui user"

// listUsers returns every user. Takes user/view.
func (h *Handlers) listUsers(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "user/view") {
		return
	}
	users, err := h.opts.Users.List(r.Context())
	if err != nil {
		failErr(w, err)
		return
	}
	views := make([]UserView, 0, len(users))
	for i := range users {
		views = append(views, h.userView(r.Context(), &users[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": views})
}

// ErrUserExists is what AddUser reports for a name the password file
// already holds.
var ErrUserExists = errors.New("the password file already has that user")

// createUser adds a user to the password file, with their folders, when
// the server has one to write. Takes user/edit.
func (h *Handlers) createUser(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "user/edit") {
		return
	}
	if h.opts.AddUser == nil {
		fail(w, http.StatusMethodNotAllowed, managedElsewhere)
		return
	}
	var req UserRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(req.Name)
	if err := h.opts.AddUser(r.Context(), name, req.Password); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrUserExists) {
			status = http.StatusConflict
		}
		fail(w, status, err.Error())
		return
	}
	user, err := h.opts.Users.GetByName(r.Context(), name)
	if err != nil {
		failErr(w, err)
		return
	}
	if len(req.Folders) > 0 {
		user.Folders = model.EncodeList(req.Folders)
		if err := h.opts.Users.Update(r.Context(), user); err != nil {
			failErr(w, err)
			return
		}
	}
	role := strings.TrimSpace(req.Role)
	if role != "" {
		if role == model.RoleAdmin && !access.UserFrom(r.Context()).CanAdmin() {
			fail(w, http.StatusForbidden, "only an admin makes another admin")
			return
		}
		admin := role == model.RoleAdmin
		base := role
		if admin {
			base = model.RoleRunner
		}
		if base != model.RoleViewer {
			if err := h.opts.Users.SetFlags(r.Context(), user, admin, base, user.Mcp, user.AgentReply, true); err != nil {
				fail(w, http.StatusBadRequest, err.Error())
				return
			}
		}
	}
	writeJSON(w, http.StatusCreated, h.userView(r.Context(), user))
}

// updateUser changes the folders a user sees, empty shows them all, or
// what the user is: the admin flag, the role and the MCP flags, which
// only an admin changes. The last admin keeps the flag; MCP turned off
// ends the user's MCP token.
func (h *Handlers) updateUser(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "user/edit") {
		return
	}
	user, err := h.opts.Users.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	var req UserRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.flags() {
		if !h.applyFlags(w, r, user, &req) {
			return
		}
	}
	if req.profileFields() {
		if h.opts.Agents == nil {
			fail(w, http.StatusNotFound, "agent profiles aren't available on this instance")
			return
		}
		profile, err := h.agentProfile(r.Context(), user.ID)
		if err != nil {
			failErr(w, err)
			return
		}
		agent := &agentRequest{
			Harness:      valueOf(req.Harness, profile.Harness),
			ModelID:      valueOf(req.ModelID, profile.ModelID),
			SystemPrompt: valueOf(req.SystemPrompt, profile.SystemPrompt),
		}
		if err := agent.apply(profile, user); err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := h.opts.Agents.Set(r.Context(), profile); err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if req.flags() || req.profileFields() {
		writeJSON(w, http.StatusOK, h.userView(r.Context(), user))
		return
	}
	user.Folders = model.EncodeList(req.Folders)
	if err := h.opts.Users.Update(r.Context(), user); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, h.userView(r.Context(), user))
}

// valueOf returns a request pointer's value or the fallback.
func valueOf(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}

// deleteUser removes a user from the password file and storage, with
// their sessions, tokens and policy, when the server has a file to
// write. Takes user/delete; an admin and yourself stay.
func (h *Handlers) deleteUser(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "user/delete") {
		return
	}
	if h.opts.RemoveUser == nil {
		fail(w, http.StatusMethodNotAllowed, managedElsewhere)
		return
	}
	user, err := h.opts.Users.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	switch {
	case user.ID == access.UserFrom(r.Context()).ID:
		fail(w, http.StatusForbidden, "you can't delete yourself")
		return
	case user.CanAdmin():
		fail(w, http.StatusForbidden, "you can't delete an admin here")
		return
	}
	if err := h.opts.RemoveUser(r.Context(), user.Name); err != nil {
		failErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// applyFlags changes what a user is, for an admin, and reports whether it succeeded.
func (h *Handlers) applyFlags(w http.ResponseWriter, r *http.Request, user *model.User, req *UserRequest) bool {
	if !access.UserFrom(r.Context()).CanAdmin() {
		fail(w, http.StatusForbidden, "only an admin changes the role, MCP and mention replies")
		return false
	}
	admin, role, mcp, reply := user.Admin, user.Role, user.Mcp, user.AgentReply
	if req.Admin != nil {
		admin = *req.Admin
	}
	if req.Role != "" {
		switch req.Role {
		case model.RoleAdmin:
			admin, role = true, model.RoleRunner
		case model.RoleRunner, model.RoleViewer:
			role = req.Role
			if req.Admin == nil {
				admin = false
			}
		default:
			fail(w, http.StatusBadRequest, "a role is admin, runner or viewer")
			return false
		}
	}
	if req.MCP != nil {
		mcp = *req.MCP
	}
	if req.AgentReply != nil {
		reply = *req.AgentReply
	}
	if !mcp && req.AgentReply == nil {
		reply = false
	}
	if req.DefaultAgent != nil && *req.DefaultAgent && !(mcp && reply) {
		fail(w, http.StatusBadRequest, "only a user who answers mentions as an agent can be the default agent")
		return false
	}
	switch err := h.opts.Users.SetFlags(r.Context(), user, admin, role, mcp, reply, false); {
	case errors.Is(err, storage.ErrLastAdmin):
		fail(w, http.StatusConflict, "the last admin keeps the admin flag")
		return false
	case err != nil:
		fail(w, http.StatusBadRequest, err.Error())
		return false
	}
	if h.opts.Agents != nil {
		on := req.DefaultAgent != nil && *req.DefaultAgent
		if req.DefaultAgent != nil || !(user.AgentReply && user.Mcp) {
			if err := h.setAgentDefault(r.Context(), user.ID, on); err != nil {
				failErr(w, err)
				return false
			}
		}
	}
	return true
}
