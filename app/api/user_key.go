package api

import (
	"errors"
	"net/http"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration/ssh/keystore"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/storage"
)

// ErrUserEncrypt refuses an encryption key for a user: the instance's one
// encryption key encrypts every secret.
var ErrUserEncrypt = errors.New("a user has no encryption key: the instance's encryption key encrypts every secret, one per instance")

// UserKeyRequest generates a user's key, or uploads a private key as one.
type UserKeyRequest struct {
	Encrypt bool   `json:"encrypt"`
	Algo    string `json:"algo"`
	Type    string `json:"type"`
	Bits    int    `json:"bits"`
	Name    string `json:"name"`
	Comment string `json:"comment"`
	Content string `json:"content"`
}

// keyRequest returns the request as a request of the key folder, with no links.
func (req *UserKeyRequest) keyRequest() KeyRequest {
	return KeyRequest{Name: req.Name, Algo: req.Algo, Type: req.Type, Bits: req.Bits, Comment: req.Comment, Content: req.Content}
}

// keysUser returns the user a key route names, nil when the request is answered.
func (h *Handlers) keysUser(w http.ResponseWriter, r *http.Request) *model.User {
	if h.keysOff(w) {
		return nil
	}
	user, err := h.opts.Users.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return nil
	}
	return user
}

// canUserKeys reports whether the reader may read or change a user's keys.
func (h *Handlers) canUserKeys(w http.ResponseWriter, r *http.Request, user *model.User) bool {
	if me := access.UserFrom(r.Context()); me != nil && me.ID == user.ID {
		return true
	}
	return h.require(w, r, "user/edit")
}

// listUserKeys returns a user's SSH keys, public halves and fingerprints only.
func (h *Handlers) listUserKeys(w http.ResponseWriter, r *http.Request) {
	user := h.keysUser(w, r)
	if user == nil || !h.canUserKeys(w, r, user) {
		return
	}
	keys, err := h.opts.Keys.Of(r.Context(), keystore.ScopeUser(user.ID), keystore.PurposeSSH)
	if err != nil {
		failErr(w, err)
		return
	}
	if keys == nil {
		keys = []keystore.Key{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"keys": keys, "dir": h.opts.Keys.Dir})
}

// generateUserKey makes an SSH key of a user.
func (h *Handlers) generateUserKey(w http.ResponseWriter, r *http.Request) {
	h.addUserKey(w, r, func(user *model.User, req UserKeyRequest) (*keystore.Key, error) {
		return h.opts.Keys.Generate(r.Context(), h.userSpec(user, req))
	})
}

// uploadUserKey stores a private key as an SSH key of a user.
func (h *Handlers) uploadUserKey(w http.ResponseWriter, r *http.Request) {
	h.addUserKey(w, r, func(user *model.User, req UserKeyRequest) (*keystore.Key, error) {
		return h.opts.Keys.Import(r.Context(), h.userSpec(user, req), []byte(req.Content))
	})
}

// userSpec returns the SSH key of the user's scope a request makes.
func (h *Handlers) userSpec(user *model.User, req UserKeyRequest) keystore.Spec {
	kr := req.keyRequest()
	spec := kr.spec(keystore.ScopeUser(user.ID))
	what := spec.Name
	if what == "" {
		what = "ssh"
	}
	spec.Name = keystore.UserKeyName(user.Name, what)
	return spec
}

// addUserKey adds the SSH key a request makes and answers its public half.
func (h *Handlers) addUserKey(w http.ResponseWriter, r *http.Request, add func(*model.User, UserKeyRequest) (*keystore.Key, error)) {
	user := h.keysUser(w, r)
	if user == nil || !h.canUserKeys(w, r, user) {
		return
	}
	var req UserKeyRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Encrypt {
		fail(w, http.StatusBadRequest, ErrUserEncrypt.Error())
		return
	}
	key, err := add(user, req)
	if err != nil {
		failKey(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"key": key})
}

// userSSHKey returns an SSH key of the user by name, nil when the request is answered.
func (h *Handlers) userSSHKey(w http.ResponseWriter, r *http.Request, user *model.User) *keystore.Key {
	key, err := h.opts.Keys.Get(r.Context(), param(r, "name"))
	if err != nil || key.Scope != keystore.ScopeUser(user.ID) || key.Encrypts() {
		failErr(w, storage.ErrNotFound)
		return nil
	}
	return key
}

// deleteUserKey retires one of a user's SSH keys and drops its links.
func (h *Handlers) deleteUserKey(w http.ResponseWriter, r *http.Request) {
	user := h.keysUser(w, r)
	if user == nil || !h.canUserKeys(w, r, user) {
		return
	}
	key := h.userSSHKey(w, r, user)
	if key == nil {
		return
	}
	if err := h.opts.Keys.Remove(r.Context(), key.Name); err != nil {
		failErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
