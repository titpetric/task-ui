//go:build integration

package storage_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// A value is the user's own, written by name, and a write leaves the rest.
func TestUserSettingStorageValues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	settings := storage.NewUserSettingStorage(newDB(t))

	values, err := settings.Values(ctx, "u1")
	assert.NoError(t, err)
	assert.Len(t, values, 0)

	value, err := settings.Get(ctx, "u1", "workspace")
	assert.NoError(t, err)
	assert.Equal(t, "", value)

	assert.NoError(t, settings.Set(ctx, "u1", map[string]string{"workspace": "malta", "default_agent": "claude"}))
	assert.NoError(t, settings.Set(ctx, "u1", map[string]string{"workspace": "internal"}))
	assert.NoError(t, settings.Set(ctx, "u2", map[string]string{"workspace": "blog"}))

	value, err = settings.Get(ctx, "u1", "workspace")
	assert.NoError(t, err)
	assert.Equal(t, "internal", value)

	values, err = settings.Values(ctx, "u1")
	assert.NoError(t, err)
	assert.Len(t, values, 2)
	assert.Equal(t, "claude", values["default_agent"])

	values, err = settings.Values(ctx, "u2")
	assert.NoError(t, err)
	assert.Len(t, values, 1)
	assert.Equal(t, "blog", values["workspace"])

	assert.Error(t, settings.Set(ctx, "", map[string]string{"workspace": "malta"}))
}
