package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// TestModelResourceRequest trims a resource's fields and keeps its default flag.
func TestModelResourceRequest(t *testing.T) {
	t.Parallel()
	resource := &model.ModelResource{}
	req := &modelResourceRequest{Name: " GPU Qwen ", Provider: " openapi ", BaseURL: " http://gpu:8080/v1 ", Model: " qwen3-coder ", Default: boolp(true)}
	req.apply(resource)
	assert.Equal(t, "GPU Qwen", resource.Name)
	assert.Equal(t, "openapi", resource.Provider)
	assert.Equal(t, "http://gpu:8080/v1", resource.BaseURL)
	assert.Equal(t, "qwen3-coder", resource.Model)
	assert.Equal(t, true, resource.DefaultResource)
}

// TestModelModelsURL resolves provider defaults and the OpenRouter API base.
func TestModelModelsURL(t *testing.T) {
	t.Parallel()
	cases := []struct {
		provider string
		base     string
		want     string
	}{
		{"openrouter", "", "https://openrouter.ai/api/v1/models"},
		{"openrouter", "https://openrouter.ai/api", "https://openrouter.ai/api/v1/models"},
		{"anthropic", "", "https://api.anthropic.com/v1/models"},
		{"anthropic", "https://api.anthropic.com", "https://api.anthropic.com/v1/models"},
		{"openai", "http://127.0.0.1:8080/v1/", "http://127.0.0.1:8080/v1/models"},
	}
	for _, tc := range cases {
		got, err := modelModelsURL(tc.provider, tc.base)
		assert.NoError(t, err)
		assert.Equal(t, tc.want, got)
	}
	_, err := modelModelsURL("openai", "")
	assert.Error(t, err)
	_, err = modelModelsURL("nope", "http://x")
	assert.Error(t, err)
}

// An OpenRouter alias in the model list resolves to its concrete target, once.
func TestFetchModelChoicesAliasTarget(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[{"id":"~deepseek/deepseek-flash-latest","name":"DeepSeek Flash Latest","alias_target":{"slug":"deepseek/deepseek-v4.1-flash-1214","name":"DeepSeek V4.1 Flash 1214"}},{"id":"deepseek/deepseek-v4.1-flash-1214","name":"DeepSeek V4.1 Flash 1214"}]}`))
	}))
	defer server.Close()
	models, err := fetchModelChoices(context.Background(), "openrouter", server.URL, "")
	assert.NoError(t, err)
	assert.Len(t, models, 1)
	assert.Equal(t, "deepseek/deepseek-v4.1-flash-1214", models[0].ID)
}
