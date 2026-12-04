package keystore_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/integration/ssh/keystore"
	"github.com/titpetric/task-ui/internal/assert"
)

// A run gets the instance keys its role or name links, every SSH key of its
// workspace, and every key of the user who started it, and no other's.
func TestLocal_ForRun(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	l := newLocal(t)

	instance, err := l.Generate(ctx, keystore.Spec{Name: "instance_role", Algo: "ed25519"})
	assert.NoError(t, err)
	assert.NoError(t, l.Link(ctx, instance.Name, []string{"admin"}, nil))

	byName, err := l.Generate(ctx, keystore.Spec{Name: "instance_user", Algo: "ed25519"})
	assert.NoError(t, err)
	assert.NoError(t, l.Link(ctx, byName.Name, nil, []string{"ann"}))

	space, err := l.Generate(ctx, keystore.Spec{Name: "space_w1", Algo: "ed25519", Scope: keystore.ScopeWorkspace("w1")})
	assert.NoError(t, err)

	mine, err := l.Generate(ctx, keystore.Spec{Name: "user_ann", Algo: "ed25519", Scope: keystore.ScopeUser("u1")})
	assert.NoError(t, err)

	other, err := l.Generate(ctx, keystore.Spec{Name: "user_bob", Algo: "ed25519", Scope: keystore.ScopeUser("u2")})
	assert.NoError(t, err)

	names, err := l.ForRun(ctx, "admin", "ann", "u1", "w1")
	assert.NoError(t, err)
	assert.Equal(t, []string{instance.Name, byName.Name, space.Name, mine.Name}, names)

	names, err = l.ForRun(ctx, "viewer", "bob", "u2", "")
	assert.NoError(t, err)
	assert.Equal(t, []string{other.Name}, names)

	names, err = l.ForRun(ctx, "viewer", "ann", "u1", "")
	assert.NoError(t, err)
	assert.Equal(t, []string{byName.Name, mine.Name}, names)
}

// The instance's SSH keys are the ones a host command can sign in with, and a
// folder with no key serves no agent.
func TestLocal_Logins(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	l := newLocal(t)

	names, err := l.Logins(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(names))

	key, err := l.Generate(ctx, keystore.Spec{Name: "deploy", Algo: "ed25519"})
	assert.NoError(t, err)
	_, err = l.Generate(ctx, keystore.Spec{Name: "space_w1", Algo: "ed25519", Scope: keystore.ScopeWorkspace("w1")})
	assert.NoError(t, err)

	names, err = l.Logins(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{key.Name}, names)

	agent, err := l.Materialize(ctx, nil)
	assert.NoError(t, err)
	assert.True(t, agent == nil)

	_, err = l.Materialize(ctx, []string{"missing"})
	assert.Error(t, err)
}
