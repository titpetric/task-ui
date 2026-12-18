package storage

import (
	"context"
	"errors"

	"github.com/titpetric/task-ui/app/model"
)

// WorkspaceStorage keeps the workspaces: directories under the root
// whose folder is the namespace of the projects cloned into their src,
// each with a home, the checkout of its home repository or an empty
// directory, that its runs get as HOME. The default workspace, internal, is
// the root itself, made on the first start and deleted like any other:
// an instance with named workspaces alone runs without it.
type WorkspaceStorage struct {
	db DB
}

// NewWorkspaceStorage returns the storage over a pool.
func NewWorkspaceStorage(db DB) *WorkspaceStorage {
	return &WorkspaceStorage{db: db}
}

// Create inserts a workspace and refuses the root's folder; one without a sort goes after the others.
func (s *WorkspaceStorage) Create(ctx context.Context, workspace *model.Workspace) error {
	if workspace.Folder == "" {
		return errors.New("a workspace needs a folder")
	}
	if model.Canonical(workspace.Folder) == model.Default {
		return errors.New("the root is no workspace: " + model.Default + " cannot be added")
	}
	if workspace.ID == "" {
		workspace.ID = model.NewID()
	}
	if workspace.Sort == 0 {
		next, err := client(s.db).Get[int64](ctx, "SELECT COALESCE(MAX(sort) + 1, 0) FROM workspace")
		if err != nil {
			return err
		}
		workspace.Sort = *next
	}
	workspace.CreatedAt = stamp()
	workspace.UpdatedAt = workspace.CreatedAt
	return client(s.db).Insert(ctx, model.WorkspaceTable, workspace)
}

// Get returns a workspace by ID.
func (s *WorkspaceStorage) Get(ctx context.Context, id string) (*model.Workspace, error) {
	workspace, err := client(s.db).Get[model.Workspace](ctx, "SELECT * FROM workspace WHERE id = ?", id)
	return workspace, notFound(err)
}

// GetByFolder returns the workspace of a folder, canonicalised first, ErrNotFound for a folder that has none.
func (s *WorkspaceStorage) GetByFolder(ctx context.Context, folder string) (*model.Workspace, error) {
	workspace, err := client(s.db).Get[model.Workspace](ctx, "SELECT * FROM workspace WHERE folder = ?", model.Canonical(folder))
	return workspace, notFound(err)
}

// List returns every workspace by sort, then by folder.
func (s *WorkspaceStorage) List(ctx context.Context) ([]model.Workspace, error) {
	return client(s.db).Select[model.Workspace](ctx, "SELECT * FROM workspace ORDER BY sort, folder")
}

// Folders returns the folder of every workspace, in List's order.
func (s *WorkspaceStorage) Folders(ctx context.Context) ([]string, error) {
	workspaces, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	folders := make([]string, 0, len(workspaces))
	for _, workspace := range workspaces {
		folders = append(folders, workspace.Folder)
	}
	return folders, nil
}

// LayoutFolders is every workspace's folder, as task-ui migrate-layout lays them out.
func (s *WorkspaceStorage) LayoutFolders(ctx context.Context) ([]string, error) {
	return client(s.db).Select[string](ctx, "SELECT folder FROM workspace ORDER BY folder")
}

// workspaceHome is a workspace's folder and home project, a missing column reading as no home.
type workspaceHome struct {
	Folder    string `db:"folder"`
	ProjectID string `db:"home_project_id"`
}

// HomeProjectIDs returns the home project ID of each workspace that names one, by folder.
func (s *WorkspaceStorage) HomeProjectIDs(ctx context.Context) (map[string]string, error) {
	rows, err := client(s.db).Select[workspaceHome](ctx,
		"SELECT folder, home_project_id FROM workspace WHERE home_project_id <> ''")
	if err != nil {
		return nil, err
	}
	homes := map[string]string{}
	for _, row := range rows {
		homes[row.Folder] = row.ProjectID
	}
	return homes, nil
}

// Update writes a workspace back, by ID.
func (s *WorkspaceStorage) Update(ctx context.Context, workspace *model.Workspace) error {
	workspace.UpdatedAt = stamp()
	return client(s.db).Update(ctx, model.WorkspaceTable, workspace, "id")
}

// Delete removes a workspace by ID, leaving its project rows to the caller.
func (s *WorkspaceStorage) Delete(ctx context.Context, id string) error {
	return client(s.db).Exec(ctx, "DELETE FROM workspace WHERE id = ?", id)
}

// PurgeInternal deletes an internal workspace row and its schedules, reporting whether a row was there.
func (s *WorkspaceStorage) PurgeInternal(ctx context.Context) (bool, error) {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM schedule WHERE folder = ?", model.Default); err != nil {
		return false, err
	}
	result, err := s.db.ExecContext(ctx, "DELETE FROM workspace WHERE folder = ?", model.Default)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}
