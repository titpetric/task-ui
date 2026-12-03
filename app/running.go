package app

import (
	"errors"
	"os"
	"strconv"
)

// markRunning reports whether the previous process left the marker, then writes this one's pid.
func markRunning(path string) (bool, error) {
	_, err := os.Stat(path)
	crashed := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o644); err != nil {
		return false, err
	}
	return crashed, nil
}

// clearRunning removes the marker after a clean shutdown.
func clearRunning(path string) error {
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
