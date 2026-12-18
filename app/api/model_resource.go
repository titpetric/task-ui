package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/storage"
)

// modelResourceRequest changes a named model endpoint and the key it takes.
type modelResourceRequest struct {
	Name     string  `json:"name"`
	Provider string  `json:"provider"`
	BaseURL  string  `json:"base_url"`
	Model    string  `json:"model"`
	Default  *bool   `json:"default_resource,omitempty"`
	APIKey   *string `json:"api_key,omitempty"`
	ClearKey bool    `json:"clear_key,omitempty"`
}

// modelResourceView reads a model resource: the key is set or not, never its value.
type modelResourceView struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Provider        string `json:"provider"`
	BaseURL         string `json:"base_url"`
	Model           string `json:"model"`
	DefaultResource bool   `json:"default_resource"`
	HasKey          bool   `json:"has_key"`
}

// harnessModelRequest changes a saved harness and model resource pair.
type harnessModelRequest struct {
	Name         string `json:"name"`
	Harness      string `json:"harness"`
	ModelID      string `json:"model_id"`
	DefaultCombo *bool  `json:"default_combo,omitempty"`
}

// harnessModelView reads a combo with the resource it names.
type harnessModelView struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Harness      string `json:"harness"`
	ModelID      string `json:"model_id"`
	ModelName    string `json:"model_name"`
	Provider     string `json:"provider"`
	BaseURL      string `json:"base_url"`
	Model        string `json:"model"`
	DefaultCombo bool   `json:"default_combo"`
}

// apply writes a model resource request onto a row.
func (req *modelResourceRequest) apply(resource *model.ModelResource) {
	resource.Name = strings.TrimSpace(req.Name)
	resource.Provider = strings.TrimSpace(req.Provider)
	resource.BaseURL = strings.TrimSpace(req.BaseURL)
	resource.Model = strings.TrimSpace(req.Model)
	if req.Default != nil {
		resource.DefaultResource = *req.Default
	}
}

// resourceView reads a resource and whether its key is set.
func (h *Handlers) resourceView(ctx context.Context, resource *model.ModelResource) (*modelResourceView, error) {
	key, err := h.modelResourceKey(ctx, resource.ID)
	if err != nil {
		return nil, err
	}
	return &modelResourceView{
		ID: resource.ID, Name: resource.Name, Provider: resource.Provider, BaseURL: resource.BaseURL,
		Model: resource.Model, DefaultResource: resource.DefaultResource, HasKey: key != nil,
	}, nil
}

// listModelResources returns every named model endpoint, secrets withheld. Takes integration/view.
func (h *Handlers) listModelResources(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/view") {
		return
	}
	if h.opts.ModelResources == nil {
		fail(w, http.StatusNotFound, "model resources aren't available on this instance")
		return
	}
	resources, err := h.opts.ModelResources.List(r.Context())
	if err != nil {
		failErr(w, err)
		return
	}
	views := make([]modelResourceView, 0, len(resources))
	for i := range resources {
		view, err := h.resourceView(r.Context(), &resources[i])
		if err != nil {
			failErr(w, err)
			return
		}
		views = append(views, *view)
	}
	writeJSON(w, http.StatusOK, map[string]any{"resources": views})
}

// getModelResource returns one model resource. Takes integration/view.
func (h *Handlers) getModelResource(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/view") {
		return
	}
	if h.opts.ModelResources == nil {
		fail(w, http.StatusNotFound, "model resources aren't available on this instance")
		return
	}
	resource, err := h.opts.ModelResources.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	view, err := h.resourceView(r.Context(), resource)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// createModelResource adds a model resource and its key. Takes integration/edit.
func (h *Handlers) createModelResource(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.ModelResources == nil {
		fail(w, http.StatusNotFound, "model resources aren't available on this instance")
		return
	}
	var req modelResourceRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	resource := &model.ModelResource{}
	req.apply(resource)
	if err := h.opts.ModelResources.Create(r.Context(), resource); err != nil {
		failErr(w, err)
		return
	}
	if err := h.applyModelResourceKey(r.Context(), resource.ID, &req); err != nil {
		failErr(w, err)
		return
	}
	view, err := h.resourceView(r.Context(), resource)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, view)
}

// updateModelResource writes a model resource back and its key. Takes integration/edit.
func (h *Handlers) updateModelResource(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.ModelResources == nil {
		fail(w, http.StatusNotFound, "model resources aren't available on this instance")
		return
	}
	resource, err := h.opts.ModelResources.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	var req modelResourceRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	req.apply(resource)
	if err := h.opts.ModelResources.Update(r.Context(), resource); err != nil {
		failErr(w, err)
		return
	}
	if err := h.applyModelResourceKey(r.Context(), resource.ID, &req); err != nil {
		failErr(w, err)
		return
	}
	view, err := h.resourceView(r.Context(), resource)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// deleteModelResource removes a model resource and its key. Takes integration/edit.
func (h *Handlers) deleteModelResource(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.ModelResources == nil {
		fail(w, http.StatusNotFound, "model resources aren't available on this instance")
		return
	}
	id := param(r, "id")
	if err := h.opts.ModelResources.Delete(r.Context(), id); err != nil {
		failErr(w, err)
		return
	}
	if err := h.setModelResourceKey(r.Context(), id, ""); err != nil {
		failErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// listModelResourceModels lists the models an OpenAI-compatible endpoint serves. Takes integration/view.
func (h *Handlers) listModelResourceModels(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/view") {
		return
	}
	if h.opts.ModelResources == nil {
		fail(w, http.StatusNotFound, "model resources aren't available on this instance")
		return
	}
	resource, err := h.opts.ModelResources.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	key, err := h.modelResourceKey(r.Context(), resource.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	base := strings.TrimRight(resource.BaseURL, "/")
	if base == "" && resource.Provider == "openrouter" {
		base = "https://openrouter.ai/api/v1"
	}
	if base == "" {
		fail(w, http.StatusBadRequest, "the model resource has no base URL")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, base+"/models", nil)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if key != nil && key.Content != "" {
		req.Header.Set("Authorization", "Bearer "+key.Content)
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		fail(w, http.StatusBadGateway, fmt.Sprintf("the endpoint answered %d: %s", resp.StatusCode, strings.TrimSpace(string(body))))
		return
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&payload); err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	models := make([]string, 0, len(payload.Data))
	for _, row := range payload.Data {
		if row.ID != "" {
			models = append(models, row.ID)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
}

// applyModelResourceKey writes or clears the key a resource request carries.
func (h *Handlers) applyModelResourceKey(ctx context.Context, id string, req *modelResourceRequest) error {
	switch {
	case req.ClearKey:
		return h.setModelResourceKey(ctx, id, "")
	case req.APIKey != nil && strings.TrimSpace(*req.APIKey) != "":
		return h.setModelResourceKey(ctx, id, *req.APIKey)
	}
	return nil
}

// modelResourceKey returns a resource's endpoint key, nil when none is set.
func (h *Handlers) modelResourceKey(ctx context.Context, id string) (*model.Secret, error) {
	if h.opts.Secrets == nil {
		return nil, nil
	}
	key, err := h.opts.Secrets.Get(ctx, model.Secret{Scope: integration.ModelScope(id), Name: integration.AgentKeyName})
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil
	}
	return key, err
}

// setModelResourceKey writes a resource's endpoint key, or removes it when empty.
func (h *Handlers) setModelResourceKey(ctx context.Context, id, key string) error {
	if h.opts.Secrets == nil {
		return fmt.Errorf("secrets aren't available on this instance")
	}
	key = strings.TrimSpace(key)
	existing, err := h.modelResourceKey(ctx, id)
	if err != nil {
		return err
	}
	if key == "" {
		if existing != nil {
			return h.opts.Secrets.Delete(ctx, existing.ID)
		}
		return nil
	}
	return h.opts.Secrets.Set(ctx, &model.Secret{Scope: integration.ModelScope(id), Name: integration.AgentKeyName, Content: key})
}

// listHarnessModels returns every combo with its resource. Takes integration/view.
func (h *Handlers) listHarnessModels(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/view") {
		return
	}
	if h.opts.HarnessModels == nil || h.opts.ModelResources == nil {
		fail(w, http.StatusNotFound, "harness models aren't available on this instance")
		return
	}
	combos, err := h.opts.HarnessModels.List(r.Context())
	if err != nil {
		failErr(w, err)
		return
	}
	views := make([]harnessModelView, 0, len(combos))
	for i := range combos {
		view, err := h.harnessModelView(r.Context(), &combos[i])
		if err != nil {
			failErr(w, err)
			return
		}
		views = append(views, *view)
	}
	writeJSON(w, http.StatusOK, map[string]any{"combos": views})
}

// getHarnessModel returns one combo. Takes integration/view.
func (h *Handlers) getHarnessModel(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/view") {
		return
	}
	if h.opts.HarnessModels == nil {
		fail(w, http.StatusNotFound, "harness models aren't available on this instance")
		return
	}
	combo, err := h.opts.HarnessModels.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	view, err := h.harnessModelView(r.Context(), combo)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// createHarnessModel adds a combo. Takes integration/edit.
func (h *Handlers) createHarnessModel(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.HarnessModels == nil {
		fail(w, http.StatusNotFound, "harness models aren't available on this instance")
		return
	}
	var req harnessModelRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	combo := &model.HarnessModel{Name: strings.TrimSpace(req.Name), Harness: strings.TrimSpace(req.Harness), ModelID: strings.TrimSpace(req.ModelID)}
	if req.DefaultCombo != nil {
		combo.DefaultCombo = *req.DefaultCombo
	}
	if err := h.opts.HarnessModels.Create(r.Context(), combo); err != nil {
		failErr(w, err)
		return
	}
	view, err := h.harnessModelView(r.Context(), combo)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, view)
}

// updateHarnessModel writes a combo back. Takes integration/edit.
func (h *Handlers) updateHarnessModel(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.HarnessModels == nil {
		fail(w, http.StatusNotFound, "harness models aren't available on this instance")
		return
	}
	combo, err := h.opts.HarnessModels.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	var req harnessModelRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	combo.Name = strings.TrimSpace(req.Name)
	combo.Harness = strings.TrimSpace(req.Harness)
	combo.ModelID = strings.TrimSpace(req.ModelID)
	if req.DefaultCombo != nil {
		combo.DefaultCombo = *req.DefaultCombo
	}
	if err := h.opts.HarnessModels.Update(r.Context(), combo); err != nil {
		failErr(w, err)
		return
	}
	view, err := h.harnessModelView(r.Context(), combo)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// deleteHarnessModel removes a combo. Takes integration/edit.
func (h *Handlers) deleteHarnessModel(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.HarnessModels == nil {
		fail(w, http.StatusNotFound, "harness models aren't available on this instance")
		return
	}
	if err := h.opts.HarnessModels.Delete(r.Context(), param(r, "id")); err != nil {
		failErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// harnessModelView reads a combo with the model resource it names.
func (h *Handlers) harnessModelView(ctx context.Context, combo *model.HarnessModel) (*harnessModelView, error) {
	view := &harnessModelView{ID: combo.ID, Name: combo.Name, Harness: combo.Harness, ModelID: combo.ModelID, DefaultCombo: combo.DefaultCombo}
	if combo.ModelID == "" || h.opts.ModelResources == nil {
		return view, nil
	}
	resource, err := h.opts.ModelResources.Get(ctx, combo.ModelID)
	if err != nil {
		return nil, err
	}
	view.ModelName, view.Provider, view.BaseURL, view.Model = resource.Name, resource.Provider, resource.BaseURL, resource.Model
	return view, nil
}
