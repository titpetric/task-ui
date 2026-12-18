package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/internal/agentcfg"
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

type modelChoice struct {
	ID            string `json:"id"`
	Name          string `json:"name,omitempty"`
	ContextLength int64  `json:"context_length,omitempty"`
	OwnedBy       string `json:"owned_by,omitempty"`
}

// modelProbeRequest asks an endpoint for its models before a resource is saved.
type modelProbeRequest struct {
	ID       string  `json:"id"`
	Provider string  `json:"provider"`
	BaseURL  string  `json:"base_url"`
	APIKey   *string `json:"api_key,omitempty"`
	ClearKey bool    `json:"clear_key,omitempty"`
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
	if wantsModelResourceKey(&req) && h.opts.Secrets == nil {
		fail(w, http.StatusConflict, "secrets aren't available on this instance")
		return
	}
	resource := &model.ModelResource{}
	req.apply(resource)
	if err := h.opts.ModelResources.Create(r.Context(), resource); err != nil {
		failErr(w, err)
		return
	}
	if err := h.applyModelResourceKey(r.Context(), resource.ID, &req); err != nil {
		if cleanupErr := h.opts.ModelResources.Delete(r.Context(), resource.ID); cleanupErr != nil {
			slog.Error("model resource not rolled back", "resource", resource.ID, "err", cleanupErr)
		}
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
	if wantsModelResourceKey(&req) && h.opts.Secrets == nil {
		fail(w, http.StatusConflict, "secrets aren't available on this instance")
		return
	}
	before := *resource
	req.apply(resource)
	if err := h.opts.ModelResources.Update(r.Context(), resource); err != nil {
		failErr(w, err)
		return
	}
	if err := h.applyModelResourceKey(r.Context(), resource.ID, &req); err != nil {
		if restoreErr := h.opts.ModelResources.Update(r.Context(), &before); restoreErr != nil {
			slog.Error("model resource not restored", "resource", resource.ID, "err", restoreErr)
		}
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
	if h.opts.Secrets != nil {
		if err := h.setModelResourceKey(r.Context(), id, ""); err != nil {
			slog.Warn("model resource key not removed", "resource", id, "err", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// listModelResourceModels lists the models a saved model resource's endpoint serves. Takes integration/view.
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
	keyContent := ""
	if key != nil {
		keyContent = key.Content
	}
	models, status, err := listModels(r.Context(), resource.Provider, resource.BaseURL, keyContent)
	if err != nil {
		fail(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
}

// probeModelResources lists the models an endpoint serves before a resource is saved. Takes integration/edit.
func (h *Handlers) probeModelResources(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	var req modelProbeRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	provider := strings.TrimSpace(req.Provider)
	if !agentcfg.ValidResourceProvider(provider) {
		fail(w, http.StatusBadRequest, fmt.Sprintf("provider %q", provider))
		return
	}
	key := ""
	if req.APIKey != nil {
		key = strings.TrimSpace(*req.APIKey)
	}
	if !req.ClearKey && key == "" && strings.TrimSpace(req.ID) != "" {
		stored, err := h.modelResourceKey(r.Context(), strings.TrimSpace(req.ID))
		if err != nil {
			failErr(w, err)
			return
		}
		if stored != nil {
			key = stored.Content
		}
	}
	models, status, err := listModels(r.Context(), provider, req.BaseURL, key)
	if err != nil {
		fail(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
}

// listModels asks an endpoint for its models, separating configuration errors from upstream failures.
func listModels(ctx context.Context, provider, baseURL, key string) ([]modelChoice, int, error) {
	target, err := modelModelsURL(provider, baseURL)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	models, err := fetchModelChoices(ctx, provider, target, key)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	return models, http.StatusOK, nil
}

// modelModelsURL resolves the model list URL for a provider and optional base URL.
func modelModelsURL(provider, baseURL string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	switch provider {
	case agentcfg.ProviderOpenRouter:
		if base == "" {
			base = "https://openrouter.ai/api/v1"
		} else if strings.HasSuffix(base, "/api") {
			base += "/v1"
		}
	case agentcfg.ProviderAnthropic:
		if base == "" {
			base = "https://api.anthropic.com/v1"
		}
	case agentcfg.ProviderOpenAI, agentcfg.ProviderOpenAPI:
		if base == "" {
			return "", fmt.Errorf("%s needs a base URL", provider)
		}
	default:
		return "", fmt.Errorf("provider %q", provider)
	}
	if provider == agentcfg.ProviderAnthropic {
		parsed, err := url.Parse(base)
		if err == nil && parsed.Host != "" && (parsed.Path == "" || parsed.Path == "/") {
			base = strings.TrimRight(base, "/") + "/v1"
		}
	}
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("the base URL needs a scheme and a host")
	}
	return base + "/models", nil
}

// fetchModelChoices reads the model list an endpoint answers.
func fetchModelChoices(ctx context.Context, provider, target, key string) ([]modelChoice, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	if provider == agentcfg.ProviderAnthropic {
		req.Header.Set("anthropic-version", "2023-06-01")
		if key != "" {
			req.Header.Set("x-api-key", key)
		}
	} else if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("the endpoint answered %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var payload struct {
		Data []struct {
			ID            string `json:"id"`
			Name          string `json:"name"`
			DisplayName   string `json:"display_name"`
			ContextLength int64  `json:"context_length"`
			OwnedBy       string `json:"owned_by"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&payload); err != nil {
		return nil, err
	}
	models := make([]modelChoice, 0, len(payload.Data))
	for _, row := range payload.Data {
		if row.ID == "" {
			continue
		}
		name := row.Name
		if name == "" {
			name = row.DisplayName
		}
		models = append(models, modelChoice{
			ID:            row.ID,
			Name:          name,
			ContextLength: row.ContextLength,
			OwnedBy:       row.OwnedBy,
		})
	}
	return models, nil
}

// wantsModelResourceKey reports whether a request carries a key to store.
func wantsModelResourceKey(req *modelResourceRequest) bool {
	return req.APIKey != nil && strings.TrimSpace(*req.APIKey) != ""
}

// applyModelResourceKey writes or clears the key a resource request carries.
func (h *Handlers) applyModelResourceKey(ctx context.Context, id string, req *modelResourceRequest) error {
	switch {
	case req.ClearKey:
		if h.opts.Secrets == nil {
			return nil
		}
		return h.setModelResourceKey(ctx, id, "")
	case wantsModelResourceKey(req):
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
