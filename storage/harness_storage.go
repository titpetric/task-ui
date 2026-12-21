package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/titpetric/task-ui/app/model"
)

// HarnessStorage keeps the harness definitions: the CLI task-ui runs for an agent profile, its arguments and install command.
type HarnessStorage struct {
	db DB
}

// NewHarnessStorage returns the storage over a pool.
func NewHarnessStorage(db DB) *HarnessStorage {
	return &HarnessStorage{db: db}
}

// ErrHarness reports a harness definition task-ui refuses.
var ErrHarness = errors.New("invalid harness")

var harnessID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// checkHarnessArgs normalises a JSON string array of arguments.
func checkHarnessArgs(name string, raw *string) error {
	args := []string{}
	if strings.TrimSpace(*raw) != "" {
		if err := json.Unmarshal([]byte(*raw), &args); err != nil {
			return fmt.Errorf("%w: %s must be a JSON string array", ErrHarness, name)
		}
	}
	data, err := json.Marshal(args)
	if err != nil {
		return err
	}
	*raw = string(data)
	return nil
}

// checkHarness normalises a harness definition and refuses an invalid one.
func checkHarness(def *model.HarnessDef) error {
	def.ID = strings.TrimSpace(def.ID)
	def.Name = strings.TrimSpace(def.Name)
	def.Command = strings.TrimSpace(def.Command)
	def.Install = strings.TrimSpace(def.Install)
	def.Description = strings.TrimSpace(def.Description)
	if !harnessID.MatchString(def.ID) {
		return fmt.Errorf("%w: id %q", ErrHarness, def.ID)
	}
	if def.Name == "" {
		return fmt.Errorf("%w: a harness needs a name", ErrHarness)
	}
	if def.Command == "" {
		return fmt.Errorf("%w: a harness needs a command", ErrHarness)
	}
	if def.Enabled != 0 {
		def.Enabled = 1
	} else {
		def.Enabled = 0
	}
	for _, field := range []struct {
		name string
		raw  *string
	}{{"args", &def.Args}, {"start_args", &def.StartArgs}, {"resume_args", &def.ResumeArgs}} {
		if err := checkHarnessArgs(field.name, field.raw); err != nil {
			return err
		}
	}
	return nil
}

// Get returns a harness definition by ID, ErrNotFound when none has it.
func (s *HarnessStorage) Get(ctx context.Context, id string) (*model.HarnessDef, error) {
	def, err := client(s.db).Get[model.HarnessDef](ctx, "SELECT * FROM harness_def WHERE id = ?", id)
	return def, notFound(err)
}

// List returns every harness definition in display order.
func (s *HarnessStorage) List(ctx context.Context) ([]model.HarnessDef, error) {
	return client(s.db).Select[model.HarnessDef](ctx, "SELECT * FROM harness_def ORDER BY sort, name, id")
}

// ListEnabled returns the harness definitions a run may offer.
func (s *HarnessStorage) ListEnabled(ctx context.Context) ([]model.HarnessDef, error) {
	return client(s.db).Select[model.HarnessDef](ctx, "SELECT * FROM harness_def WHERE enabled = 1 ORDER BY sort, name, id")
}

// Create inserts a harness definition; the ID must be free.
func (s *HarnessStorage) Create(ctx context.Context, def *model.HarnessDef) error {
	if err := checkHarness(def); err != nil {
		return err
	}
	if _, err := s.Get(ctx, def.ID); err == nil {
		return fmt.Errorf("%w: a harness named %q already exists", ErrHarness, def.ID)
	}
	now := stamp()
	def.CreatedAt, def.UpdatedAt = now, now
	return client(s.db).Insert(ctx, model.HarnessDefTable, def)
}

// Update writes a harness definition back by ID.
func (s *HarnessStorage) Update(ctx context.Context, def *model.HarnessDef) error {
	if err := checkHarness(def); err != nil {
		return err
	}
	existing, err := s.Get(ctx, def.ID)
	if err != nil {
		return err
	}
	def.CreatedAt = existing.CreatedAt
	def.UpdatedAt = stamp()
	return client(s.db).Update(ctx, model.HarnessDefTable, def, "id")
}

// Delete removes a harness definition no profile references.
func (s *HarnessStorage) Delete(ctx context.Context, id string) error {
	used, err := client(s.db).Get[int64](ctx, "SELECT COUNT(*) FROM user_agent_profile WHERE harness = ?", id)
	if err != nil {
		return err
	}
	if used != nil && *used > 0 {
		return fmt.Errorf("%w: in use by %d profiles", ErrHarness, *used)
	}
	return client(s.db).Exec(ctx, "DELETE FROM harness_def WHERE id = ?", id)
}

// harnessKnown reports whether name is a defined harness, for profile validation.
func harnessKnown(ctx context.Context, c conn, name string) bool {
	used, err := c.Get[int64](ctx, "SELECT COUNT(*) FROM harness_def WHERE id = ?", name)
	return err == nil && used != nil && *used > 0
}
