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
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// meServer is the API over a database with two workspaces and one agent.
func meServer(t *testing.T) (http.Handler, *storage.UserSettingStorage) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	spaces := storage.NewWorkspaceStorage(db)
	assert.NoError(t, spaces.Create(ctx, &model.Workspace{Folder: "malta", Title: "Malta"}))
	assert.NoError(t, spaces.Create(ctx, &model.Workspace{Folder: "blog", Title: "Blog"}))
	users := storage.NewUserStorage(db)
	assert.NoError(t, users.Create(ctx, &model.User{Name: "claude", Role: model.RoleViewer, Mcp: true, AgentReply: true}))

	settings := storage.NewUserSettingStorage(db)
	handler := api.New(api.Options{
		UserSettings: settings,
		Workspaces:   spaces,
		Users:        users,
		Catalogue:    catalogue{"malta": {ID: "malta"}},
	}).Routes()
	return handler, settings
}

// meCall sends one request as a user, with a body when there is one.
func meCall(t *testing.T, handler http.Handler, user *model.User, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/me/settings", strings.NewReader(body))
	req = req.WithContext(access.WithUser(req.Context(), user))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// meValues is a reply's settings, decoded.
func meValues(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var out struct {
		Settings map[string]string `json:"settings"`
	}
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	return out.Settings
}

// A partial write leaves the values it does not name, and each value is checked.
func TestMeSettings(t *testing.T) {
	handler, settings := meServer(t)
	ann := &model.User{ID: "u1", Name: "ann", Role: model.RoleViewer}
	bob := &model.User{ID: "u2", Name: "bob", Role: model.RoleViewer, Folders: model.EncodeList([]string{"blog"})}

	rec := meCall(t, handler, ann, http.MethodGet, "")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Len(t, meValues(t, rec), 0)

	rec = meCall(t, handler, ann, http.MethodPut, `{"workspace":"malta","default_agent":"claude"}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	values := meValues(t, rec)
	assert.Equal(t, "malta", values["workspace"])
	assert.Equal(t, "claude", values["default_agent"])

	rec = meCall(t, handler, ann, http.MethodPut, `{"voice_lang":"sl"}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	values = meValues(t, rec)
	assert.Equal(t, "malta", values["workspace"])
	assert.Equal(t, "sl", values["voice_lang"])

	rec = meCall(t, handler, ann, http.MethodPut, `{"default_place":"malta"}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "malta", meValues(t, rec)["default_place"])

	rec = meCall(t, handler, ann, http.MethodPut, `{"workspace":"nope"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	rec = meCall(t, handler, ann, http.MethodPut, `{"default_place":"nope"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	rec = meCall(t, handler, ann, http.MethodPut, `{"default_agent":"nobody"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = meCall(t, handler, bob, http.MethodPut, `{"workspace":"malta"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "malta", mustSetting(t, settings, "u1", "workspace"))

	rec = meCall(t, handler, ann, http.MethodPut, `{"default_agent":""}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "", meValues(t, rec)["default_agent"])

	rec = meCall(t, handler, ann, http.MethodPut, `{"system_template":"Be brief.\nName the file.","git_author_name":"Ann Example","git_author_email":"ann@example.com"}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	values = meValues(t, rec)
	assert.Equal(t, "Be brief.\nName the file.", values["system_template"])
	assert.Equal(t, "Ann Example", values["git_author_name"])
	assert.Equal(t, "ann@example.com", values["git_author_email"])

	rec = meCall(t, handler, ann, http.MethodPut, `{"git_author_email":"not-an-address"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	rec = meCall(t, handler, ann, http.MethodPut, `{"git_author_name":"two\nlines"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	rec = meCall(t, handler, ann, http.MethodPut, `{"git_author_email":""}`)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "", meValues(t, rec)["git_author_email"])

	rec = meCall(t, handler, nil, http.MethodGet, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	off := api.New(api.Options{}).Routes()
	rec = meCall(t, off, ann, http.MethodGet, "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// mustSetting is one stored value, fatal when the read fails.
func mustSetting(t *testing.T, settings *storage.UserSettingStorage, userID, name string) string {
	t.Helper()
	value, err := settings.Get(context.Background(), userID, name)
	assert.NoError(t, err)
	return value
}
