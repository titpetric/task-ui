package storage

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/agentcfg"
)

// ModelResourceStorage keeps the named model endpoints a user profile points at.
type ModelResourceStorage struct {
	db DB
}

// NewModelResourceStorage returns the storage over a pool.
func NewModelResourceStorage(db DB) *ModelResourceStorage {
	return &ModelResourceStorage{db: db}
}

// ErrModelResource reports a model resource task-ui does not take.
var ErrModelResource = errors.New("invalid model resource")

// checkModelResource normalises a resource and refuses a name, provider or URL it cannot use.
func checkModelResource(resource *model.ModelResource) error {
	resource.Name = strings.TrimSpace(resource.Name)
	resource.Provider = strings.TrimSpace(resource.Provider)
	resource.BaseURL = strings.TrimSpace(resource.BaseURL)
	resource.Model = strings.TrimSpace(resource.Model)
	if resource.Name == "" {
		return fmt.Errorf("%w: a model resource needs a name", ErrModelResource)
	}
	if !agentcfg.ValidResourceProvider(resource.Provider) {
		return fmt.Errorf("%w: provider %q", ErrModelResource, resource.Provider)
	}
	if resource.BaseURL == "" && resource.Provider != agentcfg.ProviderAnthropic && resource.Provider != agentcfg.ProviderOpenRouter {
		return fmt.Errorf("%w: %s needs a base URL", ErrModelResource, resource.Provider)
	}
	if resource.BaseURL != "" {
		u, err := url.Parse(resource.BaseURL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("%w: the base URL needs a scheme and a host", ErrModelResource)
		}
	}
	return nil
}

// checkModelResourceName refuses a name another model resource holds.
func checkModelResourceName(ctx context.Context, c conn, name, exceptID string) error {
	query, args := "SELECT COUNT(*) FROM model_resource WHERE name = ?", []any{name}
	if exceptID != "" {
		query, args = "SELECT COUNT(*) FROM model_resource WHERE name = ? AND id <> ?", []any{name, exceptID}
	}
	used, err := c.Get[int64](ctx, query, args...)
	if err != nil {
		return err
	}
	if used != nil && *used > 0 {
		return fmt.Errorf("%w: a model resource named %q already exists", ErrModelResource, name)
	}
	return nil
}

// Get returns a model resource by ID, ErrNotFound when none has it.
func (s *ModelResourceStorage) Get(ctx context.Context, id string) (*model.ModelResource, error) {
	resource, err := client(s.db).Get[model.ModelResource](ctx, "SELECT * FROM model_resource WHERE id = ?", id)
	return resource, notFound(err)
}

// List returns every model resource by name.
func (s *ModelResourceStorage) List(ctx context.Context) ([]model.ModelResource, error) {
	return client(s.db).Select[model.ModelResource](ctx, "SELECT * FROM model_resource ORDER BY name")
}

// Default returns the resource marked the default, ErrNotFound when none is.
func (s *ModelResourceStorage) Default(ctx context.Context) (*model.ModelResource, error) {
	resource, err := client(s.db).Get[model.ModelResource](ctx, "SELECT * FROM model_resource WHERE default_resource = 1 LIMIT 1")
	return resource, notFound(err)
}

// Create inserts a resource; a default resource clears the flag on the others.
func (s *ModelResourceStorage) Create(ctx context.Context, resource *model.ModelResource) error {
	if err := checkModelResource(resource); err != nil {
		return err
	}
	resource.ID = model.NewID()
	now := stamp()
	resource.CreatedAt, resource.UpdatedAt = now, now
	return inTx(ctx, s.db, func(c conn) error {
		if err := checkModelResourceName(ctx, c, resource.Name, ""); err != nil {
			return err
		}
		if resource.DefaultResource {
			if err := c.Exec(ctx, "UPDATE model_resource SET default_resource = 0, updated_at = ? WHERE default_resource = 1", now); err != nil {
				return err
			}
		}
		return c.Insert(ctx, model.ModelResourceTable, resource)
	})
}

// Update writes a resource back by ID; a default resource clears the flag on the others.
func (s *ModelResourceStorage) Update(ctx context.Context, resource *model.ModelResource) error {
	if resource.ID == "" {
		return fmt.Errorf("%w: a model resource needs an ID", ErrModelResource)
	}
	if err := checkModelResource(resource); err != nil {
		return err
	}
	existing, err := s.Get(ctx, resource.ID)
	if err != nil {
		return err
	}
	resource.CreatedAt = existing.CreatedAt
	now := stamp()
	resource.UpdatedAt = now
	return inTx(ctx, s.db, func(c conn) error {
		if err := checkModelResourceName(ctx, c, resource.Name, resource.ID); err != nil {
			return err
		}
		if resource.DefaultResource {
			if err := c.Exec(ctx, "UPDATE model_resource SET default_resource = 0, updated_at = ? WHERE id <> ? AND default_resource = 1", now, resource.ID); err != nil {
				return err
			}
		}
		return c.Update(ctx, model.ModelResourceTable, resource, "id")
	})
}

// Delete removes a resource by ID and refuses one a profile still names.
func (s *ModelResourceStorage) Delete(ctx context.Context, id string) error {
	used, err := client(s.db).Get[int64](ctx, "SELECT COUNT(*) FROM user_agent_profile WHERE model_id = ?", id)
	if err != nil {
		return err
	}
	if used != nil && *used > 0 {
		return fmt.Errorf("%w: in use by %d profiles", ErrModelResource, *used)
	}
	return client(s.db).Exec(ctx, "DELETE FROM model_resource WHERE id = ?", id)
}
