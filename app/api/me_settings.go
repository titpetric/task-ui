package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
)

// MeSettingsRequest changes a reader's own values; a field left out stays.
type MeSettingsRequest struct {
	Workspace    *string `json:"workspace,omitempty"`
	DefaultAgent *string `json:"default_agent,omitempty"`
	DefaultPlace *string `json:"default_place,omitempty"`
	VoiceMic     *string `json:"voice_mic,omitempty"`
	VoiceLang    *string `json:"voice_lang,omitempty"`
}

// meSettings returns the reader and answers 401 or 404 when their values are off.
func (h *Handlers) meSettings(w http.ResponseWriter, r *http.Request) (*model.User, bool) {
	user := access.UserFrom(r.Context())
	if user == nil {
		fail(w, http.StatusUnauthorized, "sign in first")
		return nil, false
	}
	if h.opts.UserSettings == nil {
		fail(w, http.StatusNotFound, "user settings aren't available on this instance")
		return nil, false
	}
	return user, true
}

// getMeSettings returns the reader's own values.
func (h *Handlers) getMeSettings(w http.ResponseWriter, r *http.Request) {
	user, ok := h.meSettings(w, r)
	if !ok {
		return
	}
	values, err := h.opts.UserSettings.Values(r.Context(), user.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": values})
}

// putMeSettings writes the values given and leaves the rest.
func (h *Handlers) putMeSettings(w http.ResponseWriter, r *http.Request) {
	user, ok := h.meSettings(w, r)
	if !ok {
		return
	}
	var req MeSettingsRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	changes := map[string]string{}
	if req.Workspace != nil {
		folder, err := h.meSettingWorkspace(r, user, *req.Workspace)
		if err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
		changes["workspace"] = folder
	}
	if req.DefaultPlace != nil {
		place, err := h.meSettingPlace(user, *req.DefaultPlace)
		if err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
		changes["default_place"] = place
	}
	if req.DefaultAgent != nil {
		agent, err := h.meSettingAgent(r, *req.DefaultAgent)
		if err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
		changes["default_agent"] = agent
	}
	if req.VoiceMic != nil {
		changes["voice_mic"] = *req.VoiceMic
	}
	if req.VoiceLang != nil {
		changes["voice_lang"] = *req.VoiceLang
	}
	if err := h.opts.UserSettings.Set(r.Context(), user.ID, changes); err != nil {
		failErr(w, err)
		return
	}
	values, err := h.opts.UserSettings.Values(r.Context(), user.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": values})
}

// meSettingWorkspace returns the folder of a workspace the user may open.
func (h *Handlers) meSettingWorkspace(r *http.Request, user *model.User, value string) (string, error) {
	folder := strings.TrimSpace(value)
	if folder == "" {
		return "", nil
	}
	if h.opts.Workspaces == nil {
		return "", errors.New("unknown workspace " + folder)
	}
	space, err := h.opts.Workspaces.GetByFolder(r.Context(), folder)
	if err != nil {
		return "", errors.New("unknown workspace " + folder)
	}
	if !user.CanSee(space.Folder) {
		return "", errors.New("you can't see the workspace " + folder)
	}
	return space.Folder, nil
}

// meSettingPlace returns a folder the user may open, "" for none.
func (h *Handlers) meSettingPlace(user *model.User, value string) (string, error) {
	place := strings.Trim(strings.TrimSpace(value), "/")
	if place == "" {
		return "", nil
	}
	if h.opts.Catalogue == nil || h.opts.Catalogue.Find(place) == nil {
		return "", errors.New("unknown folder " + place)
	}
	if !user.CanSee(place) {
		return "", errors.New("you can't see the folder " + place)
	}
	return place, nil
}

// meSettingAgent returns a name of a user whose mention starts the Notes agent.
func (h *Handlers) meSettingAgent(r *http.Request, value string) (string, error) {
	agent := strings.TrimSpace(value)
	if agent == "" {
		return "", nil
	}
	if h.opts.Users == nil {
		return "", errors.New("no agent named " + agent)
	}
	agents, err := h.opts.Users.Agents(r.Context())
	if err != nil {
		return "", err
	}
	if !slices.ContainsFunc(agents, func(user model.User) bool { return user.Name == agent }) {
		return "", errors.New("no agent named " + agent)
	}
	return agent, nil
}
