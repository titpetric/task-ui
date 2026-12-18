package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/agentcfg"
)

// HarnessModelStorage keeps the saved harness and model resource pairs.
type HarnessModelStorage struct {
	db DB
}

// NewHarnessModelStorage returns the storage over a pool.
func NewHarnessModelStorage(db DB) *HarnessModelStorage {
	return &HarnessModelStorage{db: db}
}

// ErrHarnessModel reports a combo task-ui does not take.
var ErrHarnessModel = errors.New("invalid harness model")

// checkHarnessModel normalises a combo and refuses a name, harness or missing resource.
func checkHarnessModel(ctx context.Context, c conn, combo *model.HarnessModel) error {
	combo.Name = strings.TrimSpace(combo.Name)
	combo.Harness = strings.TrimSpace(combo.Harness)
	if combo.Name == "" {
		return fmt.Errorf("%w: a combo needs a name", ErrHarnessModel)
	}
	if !agentcfg.ValidHarness(combo.Harness) {
		return fmt.Errorf("%w: harness %q", ErrHarnessModel, combo.Harness)
	}
	if combo.ModelID == "" {
		return fmt.Errorf("%w: a combo needs a model resource", ErrHarnessModel)
	}
	if _, err := c.Get[model.ModelResource](ctx, "SELECT * FROM model_resource WHERE id = ?", combo.ModelID); err != nil {
		return fmt.Errorf("%w: no model resource %s", ErrHarnessModel, combo.ModelID)
	}
	return nil
}

// checkHarnessModelName refuses a name another combo holds.
func checkHarnessModelName(ctx context.Context, c conn, name, exceptID string) error {
	query, args := "SELECT COUNT(*) FROM harness_model WHERE name = ?", []any{name}
	if exceptID != "" {
		query, args = "SELECT COUNT(*) FROM harness_model WHERE name = ? AND id <> ?", []any{name, exceptID}
	}
	used, err := c.Get[int64](ctx, query, args...)
	if err != nil {
		return err
	}
	if used != nil && *used > 0 {
		return fmt.Errorf("%w: a combo named %q already exists", ErrHarnessModel, name)
	}
	return nil
}

// Get returns a combo by ID, ErrNotFound when none has it.
func (s *HarnessModelStorage) Get(ctx context.Context, id string) (*model.HarnessModel, error) {
	combo, err := client(s.db).Get[model.HarnessModel](ctx, "SELECT * FROM harness_model WHERE id = ?", id)
	return combo, notFound(err)
}

// List returns every combo by name.
func (s *HarnessModelStorage) List(ctx context.Context) ([]model.HarnessModel, error) {
	return client(s.db).Select[model.HarnessModel](ctx, "SELECT * FROM harness_model ORDER BY name")
}

// Default returns the combo marked the default, ErrNotFound when none is.
func (s *HarnessModelStorage) Default(ctx context.Context) (*model.HarnessModel, error) {
	combo, err := client(s.db).Get[model.HarnessModel](ctx, "SELECT * FROM harness_model WHERE default_combo = 1 LIMIT 1")
	return combo, notFound(err)
}

// Create inserts a combo; a default combo clears the flag on the others.
func (s *HarnessModelStorage) Create(ctx context.Context, combo *model.HarnessModel) error {
	combo.ID = model.NewID()
	now := stamp()
	combo.CreatedAt, combo.UpdatedAt = now, now
	return inTx(ctx, s.db, func(c conn) error {
		if err := checkHarnessModel(ctx, c, combo); err != nil {
			return err
		}
		if err := checkHarnessModelName(ctx, c, combo.Name, ""); err != nil {
			return err
		}
		if combo.DefaultCombo {
			if err := c.Exec(ctx, "UPDATE harness_model SET default_combo = 0, updated_at = ? WHERE default_combo = 1", now); err != nil {
				return err
			}
		}
		return c.Insert(ctx, model.HarnessModelTable, combo)
	})
}

// Update writes a combo back by ID; a default combo clears the flag on the others.
func (s *HarnessModelStorage) Update(ctx context.Context, combo *model.HarnessModel) error {
	if combo.ID == "" {
		return fmt.Errorf("%w: a combo needs an ID", ErrHarnessModel)
	}
	existing, err := s.Get(ctx, combo.ID)
	if err != nil {
		return err
	}
	combo.CreatedAt = existing.CreatedAt
	now := stamp()
	combo.UpdatedAt = now
	return inTx(ctx, s.db, func(c conn) error {
		if err := checkHarnessModel(ctx, c, combo); err != nil {
			return err
		}
		if err := checkHarnessModelName(ctx, c, combo.Name, combo.ID); err != nil {
			return err
		}
		if combo.DefaultCombo {
			if err := c.Exec(ctx, "UPDATE harness_model SET default_combo = 0, updated_at = ? WHERE id <> ? AND default_combo = 1", now, combo.ID); err != nil {
				return err
			}
		}
		return c.Update(ctx, model.HarnessModelTable, combo, "id")
	})
}

// Delete removes a combo by ID and refuses one a profile still names.
func (s *HarnessModelStorage) Delete(ctx context.Context, id string) error {
	used, err := client(s.db).Get[int64](ctx, "SELECT COUNT(*) FROM user_agent_profile WHERE combo_id = ?", id)
	if err != nil {
		return err
	}
	if used != nil && *used > 0 {
		return fmt.Errorf("%w: in use by %d profiles", ErrHarnessModel, *used)
	}
	return client(s.db).Exec(ctx, "DELETE FROM harness_model WHERE id = ?", id)
}
