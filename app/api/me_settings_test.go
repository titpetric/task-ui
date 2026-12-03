package api_test

import (
	"encoding/json"
	"testing"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/internal/assert"
)

// A change carries the fields it sets and leaves the ones it omits alone.
func TestMeSettingsRequest(t *testing.T) {
	t.Parallel()
	var req api.MeSettingsRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"workspace":"malta","voice_lang":"sl"}`), &req))
	assert.Equal(t, "malta", *req.Workspace)
	assert.Equal(t, "sl", *req.VoiceLang)
	assert.Nil(t, req.DefaultAgent)
	assert.Nil(t, req.DefaultPlace)
	assert.Nil(t, req.VoiceMic)
}
