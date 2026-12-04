//go:build integration

package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration/ssh/keystore"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// userKeyServer is the API over a database with one user, one admin and a key
// folder, around ann's ID.
func userKeyServer(t *testing.T) (http.Handler, *model.User, *model.User, *keystore.Local) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	ann := &model.User{ID: "u1", Name: "ann", Role: model.RoleViewer}
	bob := &model.User{ID: "u2", Name: "bob", Role: model.RoleViewer}
	boss := &model.User{ID: "u3", Name: "boss", Role: model.RoleAdmin}

	users := storage.NewUserStorage(db)
	assert.NoError(t, users.Create(ctx, ann))
	assert.NoError(t, users.Create(ctx, bob))
	assert.NoError(t, users.Create(ctx, boss))

	keys := &keystore.Local{Dir: t.TempDir(), Rows: storage.NewKeyInfoStorage(db), Settings: storage.NewSettingStorage(db)}
	handler := api.New(api.Options{Users: users, Keys: keys}).Routes()
	return handler, ann, boss, keys
}

// userKeyCall sends one request as a user.
func userKeyCall(t *testing.T, handler http.Handler, user *model.User, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req = req.WithContext(access.WithUser(req.Context(), user))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// A user reads and changes their own keys, another user's are refused, and a
// key of one user answers no route of another's.
func TestUserKeys(t *testing.T) {
	handler, ann, boss, keys := userKeyServer(t)

	rec := userKeyCall(t, handler, ann, http.MethodGet, "/users/u1/keys", "")
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = userKeyCall(t, handler, ann, http.MethodGet, "/users/u2/keys", "")
	assert.Equal(t, http.StatusForbidden, rec.Code)

	rec = userKeyCall(t, handler, boss, http.MethodGet, "/users/u1/keys", "")
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = userKeyCall(t, handler, ann, http.MethodPost, "/users/u1/keys/generate", `{"name":"deploy","algo":"ed25519"}`)
	assert.Equal(t, http.StatusCreated, rec.Code)
	key := userKeyReply(t, rec)
	assert.Equal(t, keystore.ScopeUser("u1"), key.Scope)
	assert.Equal(t, "user_ann_deploy_ed25519", key.Name)
	assert.Equal(t, "ssh", key.Purpose)

	rec = userKeyCall(t, handler, ann, http.MethodPost, "/users/u2/keys/generate", `{"name":"deploy"}`)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	rec = userKeyCall(t, handler, ann, http.MethodPost, "/users/u1/keys/generate", `{"encrypt":true}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	names, err := keys.ForRun(context.Background(), "viewer", "ann", "u1", "")
	assert.NoError(t, err)
	assert.Equal(t, []string{"user_ann_deploy_ed25519"}, names)

	names, err = keys.ForRun(context.Background(), "viewer", "bob", "u2", "")
	assert.NoError(t, err)
	assert.Equal(t, 0, len(names))

	rec = userKeyCall(t, handler, ann, http.MethodDelete, "/users/u2/keys/user_ann_deploy_ed25519", "")
	assert.Equal(t, http.StatusForbidden, rec.Code)

	rec = userKeyCall(t, handler, ann, http.MethodDelete, "/users/u1/keys/user_ann_deploy_ed25519", "")
	assert.Equal(t, http.StatusNoContent, rec.Code)

	rec = userKeyCall(t, handler, ann, http.MethodGet, "/users/u1/keys", "")
	assert.Equal(t, http.StatusOK, rec.Code)
}

// userKeyReply is a key reply, decoded.
func userKeyReply(t *testing.T, rec *httptest.ResponseRecorder) keystore.Key {
	t.Helper()
	var out struct {
		Key keystore.Key `json:"key"`
	}
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	return out.Key
}
