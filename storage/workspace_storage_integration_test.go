//go:build integration

package storage_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

func TestWorkspaceStorage_Create(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	workspaces := storage.NewWorkspaceStorage(newDB(t))

	workspace := &model.Workspace{Folder: "malta"}
	assert.NoError(t, workspaces.Create(ctx, workspace))
	assert.True(t, model.ValidID(workspace.ID))
	assert.NotNil(t, workspace.CreatedAt)

	assert.Error(t, workspaces.Create(ctx, &model.Workspace{}), "no folder")
	assert.Error(t, workspaces.Create(ctx, &model.Workspace{Folder: "malta"}), "duplicate folder")
	assert.Error(t, workspaces.Create(ctx, &model.Workspace{Folder: model.Default}), "the root is no workspace")
}

func TestWorkspaceStorage_Get(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	workspaces := storage.NewWorkspaceStorage(newDB(t))
	workspace := &model.Workspace{Folder: "malta", Title: "Malta"}
	assert.NoError(t, workspaces.Create(ctx, workspace))

	got, err := workspaces.Get(ctx, workspace.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Malta", got.Title)

	byFolder, err := workspaces.GetByFolder(ctx, "malta")
	assert.NoError(t, err)
	assert.Equal(t, workspace.ID, byFolder.ID)

	_, err = workspaces.Get(ctx, "missing")
	assert.ErrorIs(t, err, storage.ErrNotFound)
	_, err = workspaces.GetByFolder(ctx, "missing")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

func TestWorkspaceStorage_List(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	workspaces := storage.NewWorkspaceStorage(newDB(t))
	for _, folder := range []string{"malta", "gozo"} {
		assert.NoError(t, workspaces.Create(ctx, &model.Workspace{Folder: folder}))
	}
	// An added workspace goes last.
	list, err := workspaces.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
	assert.Equal(t, "malta", list[0].Folder)
	assert.Equal(t, int64(0), list[0].Sort)
	assert.Equal(t, int64(1), list[1].Sort)

	folders, err := workspaces.Folders(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"malta", "gozo"}, folders)

	// The sort orders them, the folder breaks a tie.
	list[1].Sort = 0
	assert.NoError(t, workspaces.Update(ctx, &list[1]))
	folders, err = workspaces.Folders(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"gozo", "malta"}, folders)
	list[0].Sort = -1
	assert.NoError(t, workspaces.Update(ctx, &list[0]))
	folders, err = workspaces.Folders(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"malta", "gozo"}, folders)
}

func TestWorkspaceStorage_Update(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	workspaces := storage.NewWorkspaceStorage(newDB(t))
	workspace := &model.Workspace{Folder: "malta"}
	assert.NoError(t, workspaces.Create(ctx, workspace))

	workspace.Title, workspace.Description, workspace.SidebarLimit = "Malta", "the island", 3
	assert.NoError(t, workspaces.Update(ctx, workspace))
	got, err := workspaces.Get(ctx, workspace.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Malta", got.Title)
	assert.Equal(t, "the island", got.Description)
	assert.Equal(t, int64(3), got.SidebarLimit, "the sidebar limit round trips")
}

func TestWorkspaceStorage_Delete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	workspaces := storage.NewWorkspaceStorage(newDB(t))
	workspace := &model.Workspace{Folder: "malta"}
	assert.NoError(t, workspaces.Create(ctx, workspace))
	assert.NoError(t, workspaces.Delete(ctx, workspace.ID))
	_, err := workspaces.Get(ctx, workspace.ID)
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

// PurgeInternal removes a legacy internal row and its schedules, and reports a second run as nothing to do.
func TestWorkspaceStorage_PurgeInternal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newDB(t)
	workspaces := storage.NewWorkspaceStorage(db)
	_, err := db.ExecContext(ctx, "INSERT INTO workspace (id, folder, title) VALUES ('legacy', ?, 'Internal')", model.Default)
	assert.NoError(t, err)
	_, err = db.ExecContext(ctx, "INSERT INTO schedule (id, folder, job, expression) VALUES ('s1', ?, '@cleanup', '@daily')", model.Default)
	assert.NoError(t, err)

	removed, err := workspaces.PurgeInternal(ctx)
	assert.NoError(t, err)
	assert.True(t, removed, "the legacy row was removed")
	_, err = workspaces.GetByFolder(ctx, model.Default)
	assert.ErrorIs(t, err, storage.ErrNotFound)
	schedules := storage.NewScheduleStorage(db)
	list, err := schedules.ListByFolder(ctx, model.Default)
	assert.NoError(t, err)
	assert.Len(t, list, 0, "its schedule went with it")

	removed, err = workspaces.PurgeInternal(ctx)
	assert.NoError(t, err)
	assert.False(t, removed, "a second run finds nothing")
}

// List returns every workspace by sort, and Folders returns each one's folder.
func TestWorkspaceStorage_Order(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	workspaces := storage.NewWorkspaceStorage(newDB(t))
	assert.NoError(t, workspaces.Create(ctx, &model.Workspace{Folder: "malta", Sort: 2}))
	assert.NoError(t, workspaces.Create(ctx, &model.Workspace{Folder: "acme", Sort: 1}))
	list, err := workspaces.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
	assert.Equal(t, "acme", list[0].Folder)
	assert.Equal(t, "malta", list[1].Folder)
	folders, err := workspaces.Folders(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"acme", "malta"}, folders)
}

// A workspace's home repository, its URL and branch, is a column of the
// row: Create and Update keep it, and an empty URL is an empty home.
func TestWorkspaceStorage_Home(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newDB(t)
	workspaces := storage.NewWorkspaceStorage(db)
	workspace := &model.Workspace{Folder: "malta", HomeURL: "git@example.com:org/workspace.git", HomeBranch: "main"}
	assert.NoError(t, workspaces.Create(ctx, workspace))

	got, err := workspaces.GetByFolder(ctx, "malta")
	assert.NoError(t, err)
	assert.Equal(t, "git@example.com:org/workspace.git", got.HomeURL)
	assert.Equal(t, "main", got.HomeBranch)
	assert.Equal(t, "", got.HomeProjectID, "the old column stays empty")

	got.HomeURL, got.HomeBranch = "", ""
	assert.NoError(t, workspaces.Update(ctx, got))
	got, err = workspaces.Get(ctx, workspace.ID)
	assert.NoError(t, err)
	assert.Equal(t, "", got.HomeURL, "Remove leaves an empty home")
	assert.Equal(t, "", got.HomeBranch)
}

// The two reads task-ui migrate-layout makes: the folders in the order
// it lays them out, and the home project each workspace names. Both name
// their columns, so a database from before the migration answers them
// where SELECT * would not.
func TestWorkspaceStorage_Layout(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newDB(t)
	workspaces := storage.NewWorkspaceStorage(db)
	for _, folder := range []string{"zulu", "acme"} {
		assert.NoError(t, workspaces.Create(ctx, &model.Workspace{Folder: folder}))
	}
	// The internal row is what an older binary wrote; Create refuses it now.
	_, err := db.ExecContext(ctx, "INSERT INTO workspace (id, folder, title) VALUES ('legacy', ?, 'Internal')", model.Default)
	assert.NoError(t, err)

	folders, err := workspaces.LayoutFolders(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"acme", model.Default, "zulu"}, folders)

	homes, err := workspaces.HomeProjectIDs(ctx)
	assert.NoError(t, err)
	assert.Len(t, homes, 0, "a workspace names no home project")

	acme, err := workspaces.GetByFolder(ctx, "acme")
	assert.NoError(t, err)
	acme.HomeProjectID = "p1"
	assert.NoError(t, workspaces.Update(ctx, acme))
	homes, err = workspaces.HomeProjectIDs(ctx)
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"acme": "p1"}, homes)

	gone := storage.NewWorkspaceStorage(brokenDB(t, model.WorkspaceTable))
	_, err = gone.LayoutFolders(ctx)
	assert.ErrorContains(t, err, errNoTable)
	_, err = gone.HomeProjectIDs(ctx)
	assert.ErrorContains(t, err, errNoTable)
}

// Every method returns the driver's error. Create reads the next sort
// before it inserts, so a workspace whose sort is unset stops at that read.
func TestWorkspaceStorage_Closed(t *testing.T) {
	t.Parallel()
	workspaces := storage.NewWorkspaceStorage(closedDB(t))
	ctx := context.Background()

	assert.ErrorContains(t, workspaces.Create(ctx, &model.Workspace{Folder: "acme"}), errClosed)
	_, err := workspaces.Get(ctx, "w1")
	assert.ErrorContains(t, err, errClosed)
	_, err = workspaces.GetByFolder(ctx, "acme")
	assert.ErrorContains(t, err, errClosed)
	_, err = workspaces.List(ctx)
	assert.ErrorContains(t, err, errClosed)
	_, err = workspaces.Folders(ctx)
	assert.ErrorContains(t, err, errClosed)
	assert.ErrorContains(t, workspaces.Update(ctx, &model.Workspace{ID: "w1"}), errClosed)
	assert.ErrorContains(t, workspaces.Delete(ctx, "w1"), errClosed)
}
