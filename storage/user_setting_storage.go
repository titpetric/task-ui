package storage

import (
	"context"
	"database/sql"
	"errors"

	"github.com/titpetric/task-ui/app/model"
)

// UserSettingStorage keeps one user's values, a value by name.
type UserSettingStorage struct {
	db DB
}

// NewUserSettingStorage returns the storage over a pool.
func NewUserSettingStorage(db DB) *UserSettingStorage {
	return &UserSettingStorage{db: db}
}

// Values returns every value of a user, keyed by name.
func (s *UserSettingStorage) Values(ctx context.Context, userID string) (map[string]string, error) {
	rows, err := client(s.db).Select[model.UserSetting](ctx, "SELECT * FROM user_setting WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, row := range rows {
		values[row.Name] = row.Value
	}
	return values, nil
}

// Get returns one value of a user, "" when the user has none.
func (s *UserSettingStorage) Get(ctx context.Context, userID, name string) (string, error) {
	setting, err := client(s.db).Get[model.UserSetting](ctx, "SELECT * FROM user_setting WHERE user_id = ? AND name = ?", userID, name)
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}

// Set writes the values given and leaves the user's other values as they are.
func (s *UserSettingStorage) Set(ctx context.Context, userID string, values map[string]string) error {
	if userID == "" {
		return errors.New("a user setting needs a user")
	}
	return inTx(ctx, s.db, func(c conn) error {
		now := stamp()
		for _, name := range model.SortedKeys(values) {
			if err := c.Exec(ctx, "INSERT INTO user_setting (user_id, name, value, updated_at) VALUES (?, ?, ?, ?) ON CONFLICT(user_id, name) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at", userID, name, values[name], now); err != nil {
				return err
			}
		}
		return nil
	})
}
