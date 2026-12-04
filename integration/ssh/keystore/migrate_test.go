package keystore_test

import (
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration/ssh/keystore"
)

// A scoped key's name names what it belongs to, and the root's default
// workspace is spelled out.
func TestUserKeyName(t *testing.T) {
	t.Parallel()
	if got := keystore.UserKeyName("ann", "deploy"); got != "user_ann_deploy" {
		t.Fatalf("name = %q", got)
	}
	if got := keystore.UserKeyName("ann.lee", "ssh"); got != "user_ann-lee_ssh" {
		t.Fatalf("name = %q", got)
	}
}

func TestWorkspaceKeyName(t *testing.T) {
	t.Parallel()
	if got := keystore.WorkspaceKeyName("malta", "deploy"); got != "workspace_malta_deploy" {
		t.Fatalf("name = %q", got)
	}
	if got := keystore.WorkspaceKeyName(model.Default, "deploy"); got != "workspace_default_deploy" {
		t.Fatalf("name = %q", got)
	}
}
