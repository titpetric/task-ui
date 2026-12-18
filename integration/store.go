// Package integration keeps the settings of the services task-ui talks
// to, such as Claude Code and Beszel: API keys, tokens, addresses. They are
// secrets in a scope of their own, integration:<kind>, encrypted with the
// instance key, which the workspaces' secrets do not use, and rekeyed
// with it. That scope never
// matches a folder, so no run sees them as secrets; an integration passes
// its settings to the runs it serves.
package integration

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/secret"
)

// ScopePrefix starts an integration's secret scope.
const ScopePrefix = "integration:"

// UserScopePrefix starts the scope of a user's own secrets, user:<name>,
// such as the tokens of a linked account. It is a service scope like an
// integration's: encrypted with the instance key, listed on no Secrets
// page and read by no run.
const UserScopePrefix = "user:"

// AgentScopePrefix starts the scope holding an agent user's endpoint key, agent:<user id>.
const AgentScopePrefix = "agent:"

// AgentKeyName is the secret name of an agent user's endpoint key in its scope.
const AgentKeyName = "api_key"

// AgentScope returns the secret scope holding an agent user's endpoint key.
func AgentScope(userID string) string {
	return AgentScopePrefix + userID
}

// ModelScopePrefix starts the scope holding a model resource's endpoint key.
const ModelScopePrefix = "model:"

// ModelScope returns the secret scope holding a model resource's endpoint key.
func ModelScope(resourceID string) string {
	return ModelScopePrefix + resourceID
}

// ErrUnknown reports an integration or a setting task-ui does not know.
var ErrUnknown = errors.New("unknown integration")

// Store reads and writes the integrations' settings.
type Store struct {
	Secrets *secret.Store
}

// Values returns an integration's settings, decrypted, by field name.
func (s *Store) Values(ctx context.Context, id string) (map[string]string, error) {
	if KindOf(id) == nil {
		return nil, ErrUnknown
	}
	rows, err := s.Secrets.Scope(ctx, ScopePrefix+id)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, row := range rows {
		values[row.Name] = row.Content
	}
	return values, nil
}

// Save writes an integration's settings; an empty secret keeps its value, and an empty plain field clears it.
func (s *Store) Save(ctx context.Context, id string, values map[string]string) error {
	kind := KindOf(id)
	if kind == nil {
		return ErrUnknown
	}
	for name, value := range values {
		if field := kind.Field(name); field != nil {
			if err := field.Check(strings.TrimSpace(value)); err != nil {
				return fmt.Errorf("%w value %w", ErrUnknown, err)
			}
			continue
		}
		if kind.ToggleField(name) != nil {
			if value != "0" && value != "1" {
				return fmt.Errorf("%w value %q for %s: 0 or 1", ErrUnknown, value, name)
			}
			continue
		}
		return fmt.Errorf("%w setting %s for %s", ErrUnknown, name, id)
	}
	current, err := s.rows(ctx, id)
	if err != nil {
		return err
	}
	for _, field := range kind.Fields {
		value := strings.TrimSpace(values[field.Name])
		row, exists := current[field.Name]
		// The instance owns a fixed field, so a value sent for one is
		// dropped and a value stored for one is cleared: a reader who
		// pasted into it gets the derived address back.
		if field.Fixed() {
			if exists {
				if err := s.Secrets.Delete(ctx, row.ID); err != nil {
					return err
				}
			}
			continue
		}
		if value == "" && len(field.Options) > 0 {
			value = field.Options[0]
		}
		if value == "" && field.Secret && field.Generated && !exists {
			value = generated()
		}
		switch {
		case value == "" && field.Secret:
			continue
		case value == "" && exists:
			if err := s.Secrets.Delete(ctx, row.ID); err != nil {
				return err
			}
		case value != "":
			if err := s.Secrets.Set(ctx, &model.Secret{Scope: ScopePrefix + id, Name: field.Name, Content: value}); err != nil {
				return err
			}
		}
	}
	for _, field := range kind.Fields {
		if !field.Toggle {
			continue
		}
		state, ok := values[field.Name+".enabled"]
		if !ok {
			continue
		}
		if err := s.Secrets.Set(ctx, &model.Secret{Scope: ScopePrefix + id, Name: field.Name + "_enabled", Content: state}); err != nil {
			return err
		}
	}
	return nil
}

// Delete removes every setting an integration holds.
func (s *Store) Delete(ctx context.Context, id string) error {
	if KindOf(id) == nil {
		return ErrUnknown
	}
	rows, err := s.rows(ctx, id)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := s.Secrets.Delete(ctx, row.ID); err != nil {
			return err
		}
	}
	return nil
}

// Env returns the variables the integrations add to a run by a user of a role.
func (s *Store) Env(ctx context.Context, user, role string) (map[string]string, error) {
	vars := map[string]string{}
	for _, kind := range Kinds() {
		if !emitsEnv(kind) {
			continue
		}
		values, err := s.Values(ctx, kind.ID)
		if err != nil {
			return nil, err
		}
		if !Configured(kind, values) {
			continue
		}
		if who := strings.TrimSpace(values["who"]); who != "" && !listed(who, user) && !listed(who, role) {
			continue
		}
		for _, field := range kind.Fields {
			if field.Env == "" || !Enabled(field, values) {
				continue
			}
			value := strings.TrimSpace(values[field.Name])
			switch {
			case field.Source != "":
				value = strings.TrimSpace(values[field.Source])
			case value == "":
				value = field.Default
			}
			if field.Empty {
				value = ""
			}
			vars[field.Env] = value
		}
	}
	if _, ok := vars["ANTHROPIC_AUTH_TOKEN"]; ok {
		delete(vars, "CLAUDE_CODE_OAUTH_TOKEN")
	}
	return vars, nil
}

// emitsEnv reports an integration that sets environment variables.
func emitsEnv(kind Kind) bool {
	for _, field := range kind.Fields {
		if field.Env != "" {
			return true
		}
	}
	return false
}

// Enabled reports a setting's switch: its companion row says so, or its default without one.
func Enabled(field Field, values map[string]string) bool {
	if !field.Toggle {
		return true
	}
	state, ok := values[field.Name+"_enabled"]
	if !ok {
		return field.DefaultOn
	}
	return state == "1"
}

// generated returns a random secret, 32 bytes in hex.
func generated() string {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(raw[:])
}

// listed reports a comma separated list naming the item, or *.
func listed(list, item string) bool {
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		if name == "*" || (name != "" && name == item) {
			return true
		}
	}
	return false
}

// rows returns an integration's secret rows, still encrypted, by name.
func (s *Store) rows(ctx context.Context, id string) (map[string]model.Secret, error) {
	all, err := s.Secrets.Secrets.List(ctx)
	if err != nil {
		return nil, err
	}
	rows := map[string]model.Secret{}
	for _, row := range all {
		if row.Scope == ScopePrefix+id {
			rows[row.Name] = row
		}
	}
	return rows, nil
}

// Internal reports a secret's scope as an integration's or a user's, hidden from the secrets page.
func Internal(scope string) bool {
	return strings.HasPrefix(scope, ScopePrefix) || strings.HasPrefix(scope, UserScopePrefix) || strings.HasPrefix(scope, AgentScopePrefix) || strings.HasPrefix(scope, ModelScopePrefix)
}

// Configured reports an integration whose required settings all have a value.
func Configured(kind Kind, values map[string]string) bool {
	for _, field := range kind.Fields {
		if !field.Optional && values[field.Name] == "" {
			return false
		}
	}
	return true
}
