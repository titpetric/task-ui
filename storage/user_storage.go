package storage

import (
	"context"
	"errors"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/permission"
)

// UserStorage keeps the users, and the permission policies of the users
// and their roles.
type UserStorage struct {
	db       DB
	policies *PermissionPolicyStorage
}

// NewUserStorage returns the storage over a pool.
func NewUserStorage(db DB) *UserStorage {
	return &UserStorage{db: db, policies: NewPermissionPolicyStorage(db)}
}

// Policies returns the permission policies, the one cache of them.
func (s *UserStorage) Policies() *PermissionPolicyStorage {
	return s.policies
}

// Permissions returns what a user may do, read through the Policies cache and never an error: a policy it cannot read allows nothing.
func (s *UserStorage) Permissions(ctx context.Context, user *model.User) permission.Set {
	return s.policies.For(ctx, user)
}

// Create inserts a user. It fills in an empty ID and sets the timestamps.
func (s *UserStorage) Create(ctx context.Context, user *model.User) error {
	if user.Name == "" {
		return errors.New("a user needs a name")
	}
	if err := normalize(user); err != nil {
		return err
	}
	if user.ID == "" {
		user.ID = model.NewID()
	}
	if user.Folders == "" {
		user.Folders = model.EncodeList(nil)
	}
	user.CreatedAt = stamp()
	user.UpdatedAt = user.CreatedAt
	return client(s.db).Insert(ctx, model.UserTable, user)
}

// Get returns a user by ID.
func (s *UserStorage) Get(ctx context.Context, id string) (*model.User, error) {
	user, err := client(s.db).Get[model.User](ctx, "SELECT * FROM user WHERE id = ?", id)
	return user, notFound(err)
}

// GetByName returns a user by name, ErrNotFound for a name no user holds.
func (s *UserStorage) GetByName(ctx context.Context, name string) (*model.User, error) {
	user, err := client(s.db).Get[model.User](ctx, "SELECT * FROM user WHERE name = ?", name)
	return user, notFound(err)
}

// List returns every user by name, unpaged: the caller gets the whole table.
func (s *UserStorage) List(ctx context.Context) ([]model.User, error) {
	return client(s.db).Select[model.User](ctx, "SELECT * FROM user ORDER BY name")
}

// Count returns how many users there are.
func (s *UserStorage) Count(ctx context.Context) (int64, error) {
	count, err := client(s.db).Get[int64](ctx, "SELECT COUNT(*) FROM user")
	if err != nil {
		return 0, err
	}
	return *count, nil
}

// Update writes a user back, by ID.
func (s *UserStorage) Update(ctx context.Context, user *model.User) error {
	if err := normalize(user); err != nil {
		return err
	}
	user.UpdatedAt = stamp()
	return client(s.db).Update(ctx, model.UserTable, user, "id")
}

// normalize turns the admin role into the admin flag on a runner, as
// storage keeps it: the role column holds runner or viewer, and admin
// is the flag. Agent reply needs MCP.
func normalize(user *model.User) error {
	if !model.ValidRole(user.Role) {
		return errors.New("unknown role " + user.Role)
	}
	if user.Role == model.RoleAdmin {
		user.Admin, user.Role = true, model.RoleRunner
	}
	if user.AgentReply && !user.Mcp {
		return ErrAgentReply
	}
	return nil
}

// ErrAgentReply reports mention replies on a user without MCP.
var ErrAgentReply = errors.New("answering mentions as an agent needs MCP agent user")

// ErrLastAdmin reports a change that would leave no admin.
var ErrLastAdmin = errors.New("the last admin keeps the admin flag")

// Admins returns how many users hold the admin flag.
func (s *UserStorage) Admins(ctx context.Context) (int64, error) {
	count, err := client(s.db).Get[int64](ctx, "SELECT COUNT(*) FROM user WHERE admin = 1")
	if err != nil {
		return 0, err
	}
	return *count, nil
}

// SetFlags changes a user's admin flag, role, MCP and agent reply at
// once, refusing to take the flag from the last admin unless force.
// MCP turned off removes the user's MCP token, which stops signing in.
func (s *UserStorage) SetFlags(ctx context.Context, user *model.User, admin bool, role string, mcp, agentReply, force bool) error {
	current, err := s.Get(ctx, user.ID)
	if err != nil {
		return err
	}
	if role == model.RoleAdmin {
		admin, role = true, model.RoleRunner
	}
	if role != model.RoleRunner && role != model.RoleViewer {
		return errors.New("a role is admin, runner or viewer")
	}
	if current.Admin && !admin && !force {
		n, err := s.Admins(ctx)
		if err != nil {
			return err
		}
		if n <= 1 {
			return ErrLastAdmin
		}
	}
	current.Admin, current.Role, current.Mcp, current.AgentReply = admin, role, mcp, agentReply
	if err := s.Update(ctx, current); err != nil {
		return err
	}
	if !mcp {
		if err := NewUserAuthTokenStorage(s.db).DeleteKind(ctx, current.ID, model.TokenMCP); err != nil {
			return err
		}
	}
	*user = *current
	return nil
}

// Agents returns, by name, the users whose mention in a note starts the Notes agent as them.
func (s *UserStorage) Agents(ctx context.Context) ([]model.User, error) {
	return client(s.db).Select[model.User](ctx, "SELECT * FROM user WHERE agent_reply = 1 AND mcp = 1 ORDER BY name")
}

// Delete removes a user by ID, with the email addresses, passwords and
// tokens it signs in with, the sessions it has open and its permission
// policy. Runs, notes and history keep its name as text.
func (s *UserStorage) Delete(ctx context.Context, id string) error {
	if err := NewUserEmailStorage(s.db).DeleteByUser(ctx, id); err != nil {
		return err
	}
	if err := NewUserSessionStorage(s.db).DeleteByUser(ctx, id); err != nil {
		return err
	}
	if err := NewUserAuthPasswordStorage(s.db).DeleteByUser(ctx, id); err != nil {
		return err
	}
	if err := NewUserAuthTokenStorage(s.db).DeleteByUser(ctx, id); err != nil {
		return err
	}
	if user, err := s.Get(ctx, id); err == nil {
		if err := s.policies.DeleteSubject(ctx, permission.KindUser, user.Name); err != nil {
			return err
		}
	}
	return client(s.db).Exec(ctx, "DELETE FROM user WHERE id = ?", id)
}

// MoveFolder rewrites the folder lists of the users that name folder from,
// or a folder below from, to name it under the ID to: access follows a
// project that moves. It returns how many users changed.
func (s *UserStorage) MoveFolder(ctx context.Context, from, to string) (int, error) {
	users, err := s.List(ctx)
	if err != nil {
		return 0, err
	}
	changed := 0
	for i := range users {
		list, moved := users[i].FolderList(), false
		for j, folder := range list {
			if id, ok := model.Moved(folder, from, to); ok {
				list[j], moved = id, true
			}
		}
		if !moved {
			continue
		}
		users[i].Folders = model.EncodeList(list)
		if err := s.Update(ctx, &users[i]); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}
