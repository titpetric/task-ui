package api

import (
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration/ssh/keystore"
)

// A user's key carries the user's scope and a name under user_<name>_.
func TestUserKeyRequest(t *testing.T) {
	t.Parallel()
	h := &Handlers{}
	user := &model.User{ID: "u1", Name: "ann"}

	spec := h.userSpec(user, UserKeyRequest{Name: "deploy", Algo: "ed25519"})
	if spec.Scope != keystore.ScopeUser("u1") {
		t.Fatalf("scope = %q", spec.Scope)
	}
	if spec.Name != "user_ann_deploy" {
		t.Fatalf("name = %q", spec.Name)
	}
	if spec.Purpose != "" {
		t.Fatalf("purpose = %q, the folder defaults it to ssh", spec.Purpose)
	}

	spec = h.userSpec(user, UserKeyRequest{Algo: "rsa", Bits: 4096})
	if spec.Name != "user_ann_ssh" || spec.Bits != 4096 {
		t.Fatalf("default name = %q bits = %d", spec.Name, spec.Bits)
	}

	req := UserKeyRequest{Name: " deploy ", Algo: "ed25519", Content: "x"}
	kr := req.keyRequest()
	if kr.Name != " deploy " || kr.Content != "x" {
		t.Fatalf("the key request changed the fields: %+v", kr)
	}
}
