package keystore_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/integration/ssh/keystore"
	"github.com/titpetric/task-ui/internal/assert"
)

// A user's key is scoped by the user's ID, and an encryption key is refused
// there: an encryption key belongs to the instance.
func TestScopeUser(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "user:u1", keystore.ScopeUser("u1"))

	l := newLocal(t)
	_, err := l.Generate(context.Background(), keystore.Spec{Name: "ann", Algo: "ed25519", Purpose: keystore.PurposeEncrypt, Scope: keystore.ScopeUser("u1")})
	assert.ErrorIs(t, err, keystore.ErrNotSSH)
	key, err := l.Generate(context.Background(), keystore.Spec{Name: "ann", Algo: "ed25519", Scope: keystore.ScopeUser("u1")})
	assert.NoError(t, err)
	assert.Equal(t, "u1", key.User())
}

func TestStem(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, algo string
		bits       int
		want       string
	}{
		{"deploy", "rsa", 4096, "deploy_rsa4096"},
		{"deploy_rsa4096", "rsa", 4096, "deploy_rsa4096"},
		{"task_ssh", "ed25519", 0, "task_ssh_ed25519"},
		{"edge", "ecdsa", 384, "edge_ecdsa384"},
	} {
		got, err := keystore.Stem(c.name, c.algo, c.bits)
		assert.NoError(t, err)
		assert.Equal(t, c.want, got)
	}
	for _, bad := range []string{"", "Deploy", "a b", "-x", "../x"} {
		_, err := keystore.Stem(bad, "ed25519", 0)
		assert.ErrorIs(t, err, keystore.ErrName, bad)
	}
}
