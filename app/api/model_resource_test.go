package api

import (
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
