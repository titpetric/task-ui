package integration_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/internal/assert"
)

func TestKinds(t *testing.T) {
	t.Parallel()
	kind := integration.KindOf(integration.Beszel)
	assert.NotNil(t, kind)
	assert.True(t, kind.Field("token").Secret)
	assert.Nil(t, kind.Field("colour"))
	assert.Nil(t, integration.KindOf("nothing"))
	assert.Len(t, integration.Kinds(), 3)
	assert.Nil(t, integration.KindOf("claude"))
	assert.Nil(t, integration.KindOf("openrouter"))
	assert.Nil(t, integration.KindOf("local"))
	forgejo := integration.KindOf(integration.Forgejo)
	assert.Equal(t, []string{"ssh", "https"}, forgejo.Field("clone").Options)
	assert.True(t, forgejo.Field("secret").Generated)
	assert.True(t, forgejo.Field("token").Secret)
	assert.Equal(t, "/api/webhooks/forgejo", integration.WebhookPath)
	assert.False(t, integration.Configured(*forgejo, map[string]string{"url": "https://git.cdn.si"}))
	assert.True(t, integration.Configured(*forgejo, map[string]string{"url": "https://git.cdn.si", "token": "t"}))

	assert.False(t, integration.Configured(*kind, map[string]string{"url": "http://beszel:8090"}))
	assert.True(t, integration.Configured(*kind, map[string]string{"url": "u", "token": "t"}))
}

// Every kind carries the steps to its credential, each one with words in
// it, in the JSON the API serves too; the heading names the credential
// as its field's label, lower case unless it starts with an acronym.
func TestKind_Steps(t *testing.T) {
	t.Parallel()
	for _, kind := range integration.Kinds() {
		assert.True(t, len(kind.Steps) >= 3, kind.ID)
		for i, step := range kind.Steps {
			assert.True(t, strings.TrimSpace(step) != "", kind.ID, i)
		}
		raw, err := json.Marshal(kind)
		assert.NoError(t, err)
		assert.Contains(t, string(raw), `"steps":["`)
	}
	assert.Equal(t, "token", integration.KindOf(integration.Forgejo).Credential())
	assert.Equal(t, "token", integration.KindOf(integration.Beszel).Credential())
	assert.Equal(t, "", (&integration.Kind{Fields: []integration.Field{{Name: "secret", Secret: true, Generated: true}}}).Credential())
	forgejo := integration.KindOf(integration.Forgejo)
	assert.Contains(t, forgejo.Steps[1], "`read:user`")
	assert.Contains(t, forgejo.Field("token").Help, "read:user")
	assert.Contains(t, forgejo.Steps[4], "`<login>/<login>`")
}

// Speech to text names two paths on this machine and no credential, so
// nothing of it is a secret and nothing reaches a run as a variable.
func TestKind_STT(t *testing.T) {
	t.Parallel()
	kind := integration.KindOf(integration.STT)
	assert.NotNil(t, kind)
	assert.Equal(t, "", kind.Credential())
	for _, field := range kind.Fields {
		assert.False(t, field.Secret, field.Name)
		assert.Equal(t, "", field.Env, field.Name)
	}
	assert.True(t, kind.Field("threads").Optional)
	assert.False(t, integration.Configured(*kind, map[string]string{"bin": "/x/whisper-cli"}))
	assert.True(t, integration.Configured(*kind, map[string]string{"bin": "/x/whisper-cli", "model": "/x/m.bin"}))
}
