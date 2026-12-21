package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
)

// harnessRequest writes a harness definition.
type harnessRequest struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Command     string   `json:"command"`
	Args        []string `json:"args"`
	StartArgs   []string `json:"start_args"`
	ResumeArgs  []string `json:"resume_args"`
	Install     string   `json:"install"`
	Description string   `json:"description"`
	Sort        int64    `json:"sort"`
	Enabled     *bool    `json:"enabled,omitempty"`
}

// harnessView reads a harness definition with its arguments decoded.
type harnessView struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Command     string   `json:"command"`
	Args        []string `json:"args"`
	StartArgs   []string `json:"start_args"`
	ResumeArgs  []string `json:"resume_args"`
	Install     string   `json:"install"`
	Description string   `json:"description"`
	Sort        int64    `json:"sort"`
	Enabled     bool     `json:"enabled"`
}

// harnessArgs decodes one argument list.
func harnessArgs(raw string) []string {
	args := []string{}
	_ = json.Unmarshal([]byte(raw), &args)
	return args
}

// harnessRead turns a stored definition into its view.
func harnessRead(def *model.HarnessDef) harnessView {
	return harnessView{
		ID: def.ID, Name: def.Name, Command: def.Command, Args: harnessArgs(def.Args),
		StartArgs: harnessArgs(def.StartArgs), ResumeArgs: harnessArgs(def.ResumeArgs),
		Install: def.Install, Description: def.Description, Sort: def.Sort, Enabled: def.Enabled != 0,
	}
}

// harnessEncode encodes one argument list, empty when nil.
func harnessEncode(args []string) (string, error) {
	if args == nil {
		args = []string{}
	}
	data, err := json.Marshal(args)
	return string(data), err
}

// harnessWrite applies a request to a definition.
func (req *harnessRequest) harnessWrite(def *model.HarnessDef) error {
	if req.ID != "" {
		def.ID = strings.TrimSpace(req.ID)
	}
	def.Name = strings.TrimSpace(req.Name)
	def.Command = strings.TrimSpace(req.Command)
	def.Install = strings.TrimSpace(req.Install)
	def.Description = strings.TrimSpace(req.Description)
	def.Sort = req.Sort
	if req.Enabled != nil {
		if *req.Enabled {
			def.Enabled = 1
		} else {
			def.Enabled = 0
		}
	}
	var err error
	if def.Args, err = harnessEncode(req.Args); err != nil {
		return err
	}
	if def.StartArgs, err = harnessEncode(req.StartArgs); err != nil {
		return err
	}
	def.ResumeArgs, err = harnessEncode(req.ResumeArgs)
	return err
}

// listHarnesses returns every harness definition. Takes integration/view.
func (h *Handlers) listHarnesses(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/view") {
		return
	}
	if h.opts.Harnesses == nil {
		fail(w, http.StatusNotFound, "harnesses aren't available on this instance")
		return
	}
	defs, err := h.opts.Harnesses.List(r.Context())
	if err != nil {
		failErr(w, err)
		return
	}
	views := make([]harnessView, 0, len(defs))
	for i := range defs {
		views = append(views, harnessRead(&defs[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"harnesses": views})
}

// getHarness returns one harness definition. Takes integration/view.
func (h *Handlers) getHarness(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/view") {
		return
	}
	if h.opts.Harnesses == nil {
		fail(w, http.StatusNotFound, "harnesses aren't available on this instance")
		return
	}
	def, err := h.opts.Harnesses.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, harnessRead(def))
}

// createHarness adds a harness definition. Takes integration/edit.
func (h *Handlers) createHarness(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.Harnesses == nil {
		fail(w, http.StatusNotFound, "harnesses aren't available on this instance")
		return
	}
	var req harnessRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	def := &model.HarnessDef{Enabled: 1}
	if err := req.harnessWrite(def); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.opts.Harnesses.Create(r.Context(), def); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, harnessRead(def))
}

// updateHarness writes a harness definition. Takes integration/edit.
func (h *Handlers) updateHarness(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.Harnesses == nil {
		fail(w, http.StatusNotFound, "harnesses aren't available on this instance")
		return
	}
	def, err := h.opts.Harnesses.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	var req harnessRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := req.harnessWrite(def); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	def.ID = param(r, "id")
	if err := h.opts.Harnesses.Update(r.Context(), def); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, harnessRead(def))
}

// deleteHarness removes a harness definition no profile uses. Takes integration/edit.
func (h *Handlers) deleteHarness(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.Harnesses == nil {
		fail(w, http.StatusNotFound, "harnesses aren't available on this instance")
		return
	}
	if err := h.opts.Harnesses.Delete(r.Context(), param(r, "id")); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// installHarness runs a harness definition's install command. Takes integration/edit.
func (h *Handlers) installHarness(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "integration/edit") {
		return
	}
	if h.opts.Harnesses == nil {
		fail(w, http.StatusNotFound, "harnesses aren't available on this instance")
		return
	}
	def, err := h.opts.Harnesses.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	if strings.TrimSpace(def.Install) == "" {
		fail(w, http.StatusBadRequest, "the harness "+def.ID+" has no install command")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", "-lc", def.Install)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		fail(w, http.StatusBadGateway, fmt.Sprintf("%v\n%s", err, strings.TrimSpace(out.String())))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": def.ID, "output": out.String()})
}
