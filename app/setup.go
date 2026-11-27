package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
)

// setupMarker is the file a new data directory leaves while the default admin is in place.
const setupMarker = ".setup"

// setupUser is the admin a new data directory makes, replaced by the setup page.
const setupUser = "admin"

// setupPassword is the password the default admin gets, known to whoever reads this file.
const setupPassword = "admin"

// setupPath returns where the marker of a pending setup is kept.
func (a *App) setupPath() string {
	return filepath.Join(a.Config.DataDir, setupMarker)
}

// setupPending reports whether the default admin still waits to be replaced.
func (a *App) setupPending() bool {
	return a.setupOn.Load()
}

// seedAdmin writes the default admin to a missing password file. A file someone edits and a database that holds users are left as they are.
func (a *App) seedAdmin(ctx context.Context) error {
	if _, err := os.Stat(a.Config.Htpasswd); !errors.Is(err, os.ErrNotExist) {
		return nil
	}
	users, err := a.Storage.Users.List(ctx)
	if err != nil || len(users) > 0 {
		return err
	}
	hash, err := access.HashPassword(setupPassword)
	if err != nil {
		return err
	}
	if err := access.SetHtpasswd(a.Config.Htpasswd, setupUser, hash); err != nil {
		return err
	}
	if err := os.WriteFile(a.setupPath(), []byte(setupUser+"\n"), 0o600); err != nil {
		return err
	}
	slog.Warn("the password file holds admin/admin until the setup page replaces it", "file", a.Config.Htpasswd)
	return nil
}

// settleSetup reads whether a setup is pending, and removes a marker whose admin is gone.
func (a *App) settleSetup(ctx context.Context) error {
	if _, err := os.Stat(a.setupPath()); err != nil {
		a.setupOn.Store(false)
		return nil
	}
	if _, err := a.Storage.Users.GetByName(ctx, setupUser); err == nil {
		a.setupOn.Store(true)
		return nil
	}
	if err := os.Remove(a.setupPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	a.setupOn.Store(false)
	return nil
}

// setupRedirect keeps a pending instance on the setup page until the default admin is replaced.
func (a *App) setupRedirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.setupPending() && r.Method == http.MethodGet && r.URL.Path != "/setup" && r.URL.Path != "/login" {
			http.Redirect(w, r, "/setup", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// setup adds the user the form names as an admin, removes the default admin and signs the reader in as the new user.
func (a *App) setup(w http.ResponseWriter, r *http.Request) {
	if !a.setupPending() {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	back := func(code string) {
		http.Redirect(w, r, "/setup?error="+code, http.StatusSeeOther)
	}
	switch {
	case name == setupUser:
		back("same")
		return
	case !userName.MatchString(name):
		back("name")
		return
	case len(password) < 8:
		back("password")
		return
	case r.PostFormValue("confirm") != password:
		back("confirm")
		return
	}

	ctx := r.Context()
	if err := a.UsersFile.Add(ctx, a.Storage.Users, a.Storage.Passwords, name, password); err != nil {
		if errors.Is(err, ErrUserExists) {
			back("exists")
			return
		}
		slog.Error("adding the setup user", "user", name, "err", err)
		back("failed")
		return
	}
	user, err := a.Storage.Users.GetByName(ctx, name)
	if err != nil {
		slog.Error("reading the setup user", "user", name, "err", err)
		back("failed")
		return
	}
	user.Admin, user.Role = true, model.RoleRunner
	if err := a.Storage.Users.Update(ctx, user); err != nil {
		slog.Error("making the setup user an admin", "user", name, "err", err)
		back("failed")
		return
	}
	if err := a.UsersFile.Remove(ctx, a.Storage.Users, a.Storage.Passwords, setupUser); err != nil {
		slog.Error("removing the default admin", "user", setupUser, "err", err)
		back("failed")
		return
	}
	if err := os.Remove(a.setupPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("removing the setup marker", "file", a.setupPath(), "err", err)
		back("failed")
		return
	}
	a.setupOn.Store(false)
	if err := a.Guard.SetCookie(w, r, user); err != nil {
		http.Error(w, "sign in failed", http.StatusInternalServerError)
		return
	}
	slog.Info("setup complete: the default admin is removed", "user", name)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
