//go:build integration

package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/secret"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/integration/ssh/keystore"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// modelResourceEnv is an API over one database with the model registry and optional secrets.
type modelResourceEnv struct {
	handler   http.Handler
	users     *storage.UserStorage
	agents    *storage.AgentStorage
	resources *storage.ModelResourceStorage
	combos    *storage.HarnessModelStorage
	secrets   *secret.Store
	keys      *keystore.Local
	admin     *model.User
}

// newModelResourceEnv builds the API over one database, with secrets and an instance key when asked.
func newModelResourceEnv(t *testing.T, withSecrets, withKey bool) *modelResourceEnv {
	t.Helper()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	users := storage.NewUserStorage(db)
	admin := &model.User{ID: "u-admin", Name: "admin", Role: model.RoleAdmin, Admin: true}
	assert.NoError(t, users.Create(ctx, admin))
	agents := storage.NewAgentStorage(db)
	keys := &keystore.Local{Dir: t.TempDir(), Rows: storage.NewKeyInfoStorage(db), Settings: storage.NewSettingStorage(db)}
	if withKey {
		_, err = keys.Generate(ctx, keystore.Spec{Name: "instance", Purpose: keystore.PurposeEncrypt, Scope: storage.ScopeInstance})
		assert.NoError(t, err)
	}
	var secrets *secret.Store
	if withSecrets {
		secrets = secret.New(storage.NewSecretStorage(db), secret.NewVault(keys.Vault(storage.ScopeInstance)))
	}
	handler := api.New(api.Options{
		Users: users, Agents: agents, ModelResources: agents.Models, HarnessModels: agents.Combos, Harnesses: agents.Harnesses, Secrets: secrets,
	}).Routes()
	return &modelResourceEnv{
		handler: handler, users: users, agents: agents, resources: agents.Models, combos: agents.Combos,
		secrets: secrets, keys: keys, admin: admin,
	}
}

// modelResourceCall sends one request as the admin.
func modelResourceCall(t *testing.T, env *modelResourceEnv, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	rec := httptest.NewRecorder()
	asUser(env.admin, env.handler).ServeHTTP(rec, httptest.NewRequest(method, path, reader))
	return rec
}

// modelResourceReply is a resource or combo view, decoded.
type modelResourceReply struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	ModelID string `json:"model_id"`
	HasKey  bool   `json:"has_key"`
}

// modelResourceDecode decodes a JSON reply into out.
func modelResourceDecode(t *testing.T, rec *httptest.ResponseRecorder, out any) {
	t.Helper()
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), out))
}

// Model resources and combos validate names, store endpoint keys, and refuse deletes while referenced.
func TestModelResourceAPI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newModelResourceEnv(t, true, true)

	rec := modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"GPU Qwen","provider":"openapi","base_url":"http://gpu:8080/v1","model":"qwen3-coder","api_key":"sk-test"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var resource modelResourceReply
	modelResourceDecode(t, rec, &resource)
	assert.True(t, resource.HasKey)
	row, err := env.secrets.Get(ctx, model.Secret{Scope: integration.ModelScope(resource.ID), Name: integration.AgentKeyName})
	assert.NoError(t, err)
	assert.Equal(t, "sk-test", row.Content)

	rec = modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"GPU Qwen","provider":"openapi","base_url":"http://gpu:8080/v1"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	resources, err := env.resources.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, resources, 1)

	rec = modelResourceCall(t, env, http.MethodPut, "/model-resources/"+resource.ID, `{"name":"GPU Qwen","provider":"openapi","base_url":"http://gpu:8080/v1","model":"qwen3-max"}`)
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = modelResourceCall(t, env, http.MethodPost, "/harness-models", `{"name":"GPU Claude","harness":"claude","model_id":"`+resource.ID+`"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var combo modelResourceReply
	modelResourceDecode(t, rec, &combo)
	assert.Equal(t, resource.ID, combo.ModelID)

	rec = modelResourceCall(t, env, http.MethodPost, "/harness-models", `{"name":"GPU Claude","harness":"claude","model_id":"`+resource.ID+`"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = modelResourceCall(t, env, http.MethodDelete, "/model-resources/"+resource.ID, "")
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = modelResourceCall(t, env, http.MethodDelete, "/harness-models/"+combo.ID, "")
	assert.Equal(t, http.StatusNoContent, rec.Code)
	rec = modelResourceCall(t, env, http.MethodDelete, "/model-resources/"+resource.ID, "")
	assert.Equal(t, http.StatusNoContent, rec.Code)
	_, err = env.secrets.Get(ctx, model.Secret{Scope: integration.ModelScope(resource.ID), Name: integration.AgentKeyName})
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

// Without a secret store a keyed resource is refused before creation and an unkeyed one still deletes.
func TestModelResourceWithoutSecrets(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newModelResourceEnv(t, false, false)

	rec := modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"Local","provider":"openapi","base_url":"http://127.0.0.1:8080/v1","api_key":"sk-test"}`)
	assert.Equal(t, http.StatusConflict, rec.Code)
	resources, err := env.resources.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, resources, 0)

	rec = modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"Local","provider":"openapi","base_url":"http://127.0.0.1:8080/v1"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var resource modelResourceReply
	modelResourceDecode(t, rec, &resource)
	rec = modelResourceCall(t, env, http.MethodDelete, "/model-resources/"+resource.ID, "")
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

// A key write that fails leaves no new resource and restores an updated one.
func TestModelResourceKeyFailureRollback(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newModelResourceEnv(t, true, false)

	rec := modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"NoKey","provider":"openai","base_url":"http://127.0.0.1:8080/v1","api_key":"sk-test"}`)
	assert.Equal(t, http.StatusConflict, rec.Code)
	resources, err := env.resources.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, resources, 0)

	rec = modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"Original","provider":"openai","base_url":"http://127.0.0.1:8080/v1","model":"one"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var resource modelResourceReply
	modelResourceDecode(t, rec, &resource)

	rec = modelResourceCall(t, env, http.MethodPut, "/model-resources/"+resource.ID, `{"name":"Changed","provider":"openai","base_url":"http://127.0.0.1:8080/v1","model":"two","api_key":"sk-test"}`)
	assert.Equal(t, http.StatusConflict, rec.Code)
	stored, err := env.resources.Get(ctx, resource.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Original", stored.Name)
	assert.Equal(t, "one", stored.Model)
	_, err = env.secrets.Get(ctx, model.Secret{Scope: integration.ModelScope(resource.ID), Name: integration.AgentKeyName})
	assert.True(t, errors.Is(err, storage.ErrNotFound))
}

// A probe lists models before save with a typed key, and with a saved key when the field is blank.
func TestModelResourceProbe(t *testing.T) {
	t.Parallel()
	env := newModelResourceEnv(t, true, true)
	auth := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[{"id":"deepseek/deepseek-flash-latest","name":"DeepSeek Flash Latest","context_length":131072,"owned_by":"deepseek"}]}`))
	}))
	defer server.Close()

	rec := modelResourceCall(t, env, http.MethodPost, "/model-resources/probe", `{"provider":"openai","base_url":"`+server.URL+`","api_key":"sk-typed"}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "Bearer sk-typed", auth)
	var probe struct {
		Models []struct {
			ID            string `json:"id"`
			Name          string `json:"name"`
			ContextLength int64  `json:"context_length"`
			OwnedBy       string `json:"owned_by"`
		} `json:"models"`
	}
	modelResourceDecode(t, rec, &probe)
	assert.Len(t, probe.Models, 1)
	assert.Equal(t, "deepseek/deepseek-flash-latest", probe.Models[0].ID)
	assert.Equal(t, "DeepSeek Flash Latest", probe.Models[0].Name)
	assert.Equal(t, int64(131072), probe.Models[0].ContextLength)
	assert.Equal(t, "deepseek", probe.Models[0].OwnedBy)

	rec = modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"Saved","provider":"openai","base_url":"`+server.URL+`","api_key":"sk-stored"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var resource modelResourceReply
	modelResourceDecode(t, rec, &resource)

	auth = ""
	rec = modelResourceCall(t, env, http.MethodPost, "/model-resources/probe", `{"id":"`+resource.ID+`","provider":"openai","base_url":"`+server.URL+`"}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "Bearer sk-stored", auth)

	rec = modelResourceCall(t, env, http.MethodPost, "/model-resources/probe", `{"provider":"nope","base_url":"http://127.0.0.1:1"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// Harnesses are added, installed, edited and deleted, and a harness a combo names stays.
func TestHarnessAPI(t *testing.T) {
	t.Parallel()
	env := newModelResourceEnv(t, false, false)
	rec := modelResourceCall(t, env, http.MethodPost, "/harnesses", `{"id":"test-cli","name":"Test CLI","command":"test-cli","args":["run","{prompt}"],"start_args":["--session-id","{session}"],"resume_args":["--resume","{session}"],"install":"true"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var view struct {
		ID         string   `json:"id"`
		Args       []string `json:"args"`
		StartArgs  []string `json:"start_args"`
		ResumeArgs []string `json:"resume_args"`
	}
	modelResourceDecode(t, rec, &view)
	assert.Equal(t, "test-cli", view.ID)
	assert.Equal(t, []string{"run", "{prompt}"}, view.Args)
	assert.Equal(t, []string{"--session-id", "{session}"}, view.StartArgs)
	assert.Equal(t, []string{"--resume", "{session}"}, view.ResumeArgs)

	rec = modelResourceCall(t, env, http.MethodPost, "/harnesses/test-cli/install", "")
	assert.Equal(t, http.StatusOK, rec.Code)
	rec = modelResourceCall(t, env, http.MethodPut, "/harnesses/test-cli", `{"name":"Test CLI 2","command":"test-cli","args":["{prompt}"],"start_args":[],"resume_args":[],"install":""}`)
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"Local","provider":"openai","base_url":"http://127.0.0.1:1/v1"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var resource modelResourceReply
	modelResourceDecode(t, rec, &resource)
	rec = modelResourceCall(t, env, http.MethodPost, "/harness-models", `{"name":"Test combo","harness":"test-cli","model_id":"`+resource.ID+`"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var combo modelResourceReply
	modelResourceDecode(t, rec, &combo)
	rec = modelResourceCall(t, env, http.MethodDelete, "/harnesses/test-cli", "")
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	rec = modelResourceCall(t, env, http.MethodDelete, "/harness-models/"+combo.ID, "")
	assert.Equal(t, http.StatusNoContent, rec.Code)
	rec = modelResourceCall(t, env, http.MethodDelete, "/harnesses/test-cli", "")
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

// The agent proxy injects the stored key, forces the configured model and refuses another model.
func TestAgentProxy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newModelResourceEnv(t, true, true)
	var calls int
	var gotAuth, gotPath, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		data, _ := io.ReadAll(r.Body)
		gotBody = string(data)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	rec := modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"Proxy resource","provider":"openai","base_url":"`+server.URL+`","model":"allowed-model","api_key":"sk-real"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var resource modelResourceReply
	modelResourceDecode(t, rec, &resource)
	rec = modelResourceCall(t, env, http.MethodPost, "/harness-models", `{"name":"Proxy combo","harness":"claude","model_id":"`+resource.ID+`"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var combo modelResourceReply
	modelResourceDecode(t, rec, &combo)
	agentUser := &model.User{ID: "u-proxy", Name: "proxy", Role: model.RoleViewer, AgentReply: true, Mcp: true}
	assert.NoError(t, env.users.Create(ctx, agentUser))
	assert.NoError(t, env.agents.Set(ctx, &model.UserAgentProfile{UserID: agentUser.ID, Harness: "claude", ComboID: combo.ID}))

	route := asUser(agentUser, env.handler)
	request := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		route.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	rec = request(http.MethodPost, "/agent/openai/v1/chat/completions", `{"model":"expensive-model","messages":[]}`)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Equal(t, 0, calls)

	rec = request(http.MethodPost, "/agent/openai/v1/chat/completions", `{"messages":[]}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, 1, calls)
	assert.Equal(t, "Bearer sk-real", gotAuth)
	assert.Equal(t, "/v1/chat/completions", gotPath)
	assert.Contains(t, gotBody, `"model":"allowed-model"`)

	rec = request(http.MethodGet, "/agent/openai/v1/models", "")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"id":"allowed-model"`)
	assert.Equal(t, 1, calls)
}

// The agent view reports the key of the resource its combo names.
func TestAgentViewComboKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	env := newModelResourceEnv(t, true, true)

	agentUser := &model.User{ID: "u-agent", Name: "agent", Role: model.RoleViewer, AgentReply: true, Mcp: true}
	assert.NoError(t, env.users.Create(ctx, agentUser))
	rec := modelResourceCall(t, env, http.MethodPost, "/model-resources", `{"name":"Keyed","provider":"openai","base_url":"http://127.0.0.1:8080/v1","api_key":"sk-test"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var resource modelResourceReply
	modelResourceDecode(t, rec, &resource)
	rec = modelResourceCall(t, env, http.MethodPost, "/harness-models", `{"name":"Combo","harness":"claude","model_id":"`+resource.ID+`"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	var combo modelResourceReply
	modelResourceDecode(t, rec, &combo)
	assert.NoError(t, env.agents.Set(ctx, &model.UserAgentProfile{UserID: agentUser.ID, Harness: "claude", ComboID: combo.ID}))

	rec = modelResourceCall(t, env, http.MethodGet, "/users/"+agentUser.ID+"/agent", "")
	assert.Equal(t, http.StatusOK, rec.Code)
	var view struct {
		ComboID string `json:"combo_id"`
		HasKey  bool   `json:"has_key"`
	}
	modelResourceDecode(t, rec, &view)
	assert.Equal(t, combo.ID, view.ComboID)
	assert.True(t, view.HasKey)

	rec = modelResourceCall(t, env, http.MethodDelete, "/harness-models/"+combo.ID, "")
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
