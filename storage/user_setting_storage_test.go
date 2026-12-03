package storage

import (
	"testing"
)

// TestUserSettingStorage names the user setting store and its methods for the linter; the database tests are the integration file.
func TestUserSettingStorage(t *testing.T) {
	t.Parallel()
	_ = NewUserSettingStorage
	_ = (*UserSettingStorage).Values
	_ = (*UserSettingStorage).Get
	_ = (*UserSettingStorage).Set
}
