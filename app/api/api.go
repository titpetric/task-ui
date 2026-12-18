// Package api implements the JSON endpoints of task-ui: the folders and
// their jobs, runs and their frames, artifacts, schedules, projects,
// workspaces, users and secrets, and the websocket a window attaches to
// a run with.
//
// Handlers decode, check permissions, call storage and the runner, map
// errors to status codes and encode. The user comes from the context,
// put there by access.Guard, which the composition mounts in front.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"sync"

	chi "github.com/go-chi/chi/v5"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/inventory/hostrun"
	"github.com/titpetric/task-ui/feature/note"
	"github.com/titpetric/task-ui/feature/recording"
	"github.com/titpetric/task-ui/feature/secret"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/integration/beszel"
	"github.com/titpetric/task-ui/integration/ssh/keystore"
	"github.com/titpetric/task-ui/internal/hours"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// Handlers serves the API. The route set does not grow: a change adds a route only for a need
// the others cannot serve, and states the reason.
type Handlers struct {
	opts Options
	// summarizing holds the runs Run and summarize waits on, by ID, the
	// first of a batch, until the summary's thread exists.
	summarizing sync.Map
}

// New returns the handlers over the options; an optional one left nil answers 404 on its own routes.
func New(opts Options) *Handlers {
	return &Handlers{opts: opts}
}

// Routes returns the router to mount under /api; every route expects the user on the context.
func (h *Handlers) Routes() http.Handler {
	r := chi.NewRouter()

	r.Get("/folders", h.listFolders)
	r.Get("/folders/*", h.folderActions)

	r.Get("/runs", h.listRuns)
	r.Post("/runs", h.startRun)
	r.Get("/runs/{id}", h.getRun)
	r.Post("/runs/{id}/stop", h.stopRun)
	r.Post("/runs/{id}/kill", h.killRun)
	// A run that was killed, stopped or failed is started again from its
	// own ID: no caller holds the inputs a stored run keeps.
	r.Post("/runs/{id}/rerun", h.rerunRun)
	r.Get("/runs/{id}/frame.svg", h.frameSVG)
	r.Get("/runs/{id}/frame.txt", h.frameText)
	r.Get("/runs/{id}/cast", h.cast)
	r.Get("/runs/{id}/summary", h.runSummary)
	r.Post("/runs/{id}/summary", h.summarizeRun)
	r.Handle("/runs/{id}/attach", h.attach())

	r.Get("/artifacts", h.listArtifacts)
	r.Delete("/artifacts", h.emptyArtifacts)
	r.Get("/artifacts/tree", h.artifactTree)
	r.Get("/artifacts/tree/*", h.artifactTree)
	r.Get("/artifacts/files/*", h.viewArtifactFile)
	r.Put("/artifacts/files/*", h.writeArtifactFile)
	r.Delete("/artifacts/files/*", h.deleteArtifactFile)
	r.Get("/artifacts/{id}", h.downloadArtifact)
	r.Delete("/artifacts/{id}", h.deleteArtifact)

	r.Get("/schedules", h.listSchedules)
	r.Post("/schedules", h.createSchedule)
	r.Get("/schedules/{id}", h.getSchedule)
	r.Put("/schedules/{id}", h.updateSchedule)
	r.Delete("/schedules/{id}", h.deleteSchedule)

	r.Get("/workflows", h.listWorkflows)
	r.Post("/workflows", h.createWorkflow)
	r.Get("/workflows/{id}", h.getWorkflow)
	r.Put("/workflows/{id}", h.updateWorkflow)
	r.Delete("/workflows/{id}", h.deleteWorkflow)
	r.Get("/workflows/{id}/runs", h.listWorkflowRuns)
	r.Post("/workflows/{id}/runs", h.startWorkflow)
	r.Get("/workflow-runs", h.listRecentWorkflowRuns)
	r.Post("/workflow-runs/{id}/stop", h.stopWorkflowRun)
	r.Get("/workflow-runs/{id}/summary", h.workflowRunSummary)
	r.Post("/workflow-runs/{id}/summary", h.summarizeWorkflowRun)
	r.Get("/sse/{topic}", h.sse)

	r.Put("/retention", h.saveRetention)
	r.Get("/telemetry", h.listTelemetry)
	r.Put("/telemetry", h.saveTelemetry)
	r.Get("/sidebar", h.listSidebar)
	r.Put("/sidebar", h.saveSidebar)
	r.Get("/modules", h.listModules)
	r.Post("/modules/reload", h.reloadModules)
	r.Get("/instance", h.getInstance)
	r.Put("/instance", h.putInstance)
	r.Post("/instance/tools/check", h.checkTools)
	r.Post("/instance/tools/{id}/check", h.checkTool)

	r.Get("/integrations", h.listIntegrations)
	r.Put("/integrations/{id}", h.saveIntegration)
	r.Delete("/integrations/{id}", h.deleteIntegration)

	r.Get("/model-resources", h.listModelResources)
	r.Post("/model-resources", h.createModelResource)
	r.Post("/model-resources/probe", h.probeModelResources)
	r.Get("/model-resources/{id}", h.getModelResource)
	r.Put("/model-resources/{id}", h.updateModelResource)
	r.Delete("/model-resources/{id}", h.deleteModelResource)
	r.Get("/model-resources/{id}/models", h.listModelResourceModels)
	r.Get("/harness-models", h.listHarnessModels)
	r.Post("/harness-models", h.createHarnessModel)
	r.Get("/harness-models/{id}", h.getHarnessModel)
	r.Put("/harness-models/{id}", h.updateHarnessModel)
	r.Delete("/harness-models/{id}", h.deleteHarnessModel)
	r.Get("/harnesses", h.listHarnesses)
	r.Post("/harnesses", h.createHarness)
	r.Get("/harnesses/{id}", h.getHarness)
	r.Put("/harnesses/{id}", h.updateHarness)
	r.Delete("/harnesses/{id}", h.deleteHarness)
	r.Post("/harnesses/{id}/install", h.installHarness)
	r.Handle("/agent/anthropic/*", http.HandlerFunc(h.agentAnthropicProxy))
	r.Handle("/agent/openai/*", http.HandlerFunc(h.agentOpenAIProxy))
	r.Post("/voice/transcribe", h.voiceTranscribe)
	r.Get("/voice/ready", h.voiceReady)
	r.Post("/voice/note", h.voiceNote)
	r.Post("/voice/draft", h.voiceDraft)
	r.Post("/voice/clip", h.voiceClip)
	r.Post("/forms", h.listForms)
	r.Post("/forms/submit", h.submitAsk)
	r.Get("/inventory", h.listHosts)
	r.Post("/inventory/run", h.runOnHosts)

	r.Post("/threads", h.postThread)
	r.Get("/threads", h.listThreads)
	r.Get("/threads/{id}", h.getThread)
	r.Delete("/threads/{id}", h.deleteNote)
	r.Post("/threads/{id}/comments", h.commentNote)
	r.Get("/threads/{id}/events", h.threadEvents)
	r.Post("/threads/{id}/restart", h.restartNote)
	r.Post("/threads/{id}/read", h.readThread)
	r.Post("/threads/{id}/agent", h.setThreadAgent)
	r.Post("/threads/{id}/stop", h.stopThread)
	r.Post("/threads/{id}/kill", h.killThread)
	r.Get("/threads/messages/{id}/audio", h.threadAudio)

	r.Get("/projects", h.listProjects)
	r.Post("/projects", h.cloneProject)
	r.Get("/projects/*", h.getProject)
	r.Put("/projects/*", h.updateProject)
	r.Delete("/projects/*", h.deleteProject)

	r.Get("/workspaces", h.listWorkspaces)
	r.Post("/workspaces", h.createWorkspace)
	r.Post("/workspaces/import", h.importWorkspace)
	r.Get("/workspaces/{folder}", h.getWorkspace)
	r.Put("/workspaces/{folder}", h.updateWorkspace)
	r.Delete("/workspaces/{folder}", h.deleteWorkspace)
	r.Get("/workspaces/{folder}/threads", h.listWorkspaceThreads)
	r.Post("/workspaces/{folder}/prompt", h.promptWorkspace)
	r.Put("/workspaces/{folder}/home", h.replaceHome)
	r.Delete("/workspaces/{folder}/home", h.removeHome)
	r.Get("/prompts", h.listPrompts)
	r.Post("/prompts", h.startPrompt)

	r.Get("/search", h.searchDocs)
	r.Get("/search/browse", h.browseSearch)
	r.Get("/search/documents/{id}", h.getSearchDocument)
	r.Get("/search/documents/{id}/sections/{ordinal}", h.getSearchSection)
	r.Post("/search/reindex", h.reindexSearch)
	r.Post("/workspaces/{folder}/export", h.exportWorkspace)
	r.Get("/workspaces/{folder}/keys", h.listWorkspaceKeys)
	r.Post("/workspaces/{folder}/keys/generate", h.generateWorkspaceKey)
	r.Post("/workspaces/{folder}/keys/upload", h.uploadWorkspaceKey)
	r.Delete("/workspaces/{folder}/keys/{name}", h.deleteWorkspaceKey)

	r.Get("/users", h.listUsers)
	r.Post("/users", h.createUser)
	r.Put("/users/{id}", h.updateUser)
	r.Delete("/users/{id}", h.deleteUser)
	r.Get("/users/{id}/agent", h.getAgent)
	r.Put("/users/{id}/agent", h.putAgent)
	r.Post("/users/{id}/mcp", h.issueMCP)
	r.Delete("/users/{id}/mcp", h.disableMCP)
	r.Delete("/users/{id}/mcp/{token}", h.deleteMCPToken)
	r.Get("/users/{id}/keys", h.listUserKeys)
	r.Post("/users/{id}/keys/generate", h.generateUserKey)
	r.Post("/users/{id}/keys/upload", h.uploadUserKey)
	r.Delete("/users/{id}/keys/{name}", h.deleteUserKey)

	r.Get("/me", h.getMe)
	r.Get("/me/settings", h.getMeSettings)
	r.Put("/me/settings", h.putMeSettings)
	r.Get("/permissions", h.getPermissions)
	r.Get("/permissions/roles/{role}", h.getRolePolicy)
	r.Put("/permissions/roles/{role}", h.putRolePolicy)
	r.Get("/permissions/users/{name}", h.getUserPolicy)
	r.Put("/permissions/users/{name}", h.putUserPolicy)

	r.Get("/secrets", h.listSecrets)
	r.Post("/secrets", h.setSecret)
	r.Delete("/secrets/{id}", h.deleteSecret)
	r.Get("/secrets/{id}/reads", h.secretReads)
	r.Post("/secrets/rekey", h.rekeySecrets)

	r.Get("/keys", h.listKeys)
	r.Post("/keys/generate", h.generateKey)
	r.Post("/keys/upload", h.uploadKey)
	r.Post("/keys/encrypt/rotate", h.rotateEncryptKey)
	r.Put("/keys/{name}", h.updateKey)
	r.Post("/keys/{name}/rotate", h.rotateKey)
	r.Delete("/keys/{name}/backup", h.deleteKeyBackup)
	r.Delete("/keys/{name}", h.deleteKey)

	r.Get("/sources/*", h.getSource)
	r.Get("/files/*", h.viewFile)
	r.Put("/files/*", h.writeFile)
	r.Post("/files/push", h.pushCheckout)

	return r
}

// param returns what the route bound under name.
func param(r *http.Request, name string) string {
	if name == "folder" {
		return model.Canonical(chi.URLParam(r, name))
	}
	return chi.URLParam(r, name)
}

// folderParam returns the folder ID a wildcard route carries.
func folderParam(r *http.Request) string {
	return strings.Trim(chi.URLParam(r, "*"), "/")
}

// maxBody bounds a request body.
const maxBody = 1 << 20

// readJSON decodes the body into v.
func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	data, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("a JSON body is needed")
	}
	return json.Unmarshal(data, v)
}

// writeJSON encodes v with a status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// fail answers with an error message.
func fail(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// failErr answers with the status an error maps to.
func failErr(w http.ResponseWriter, err error) {
	fail(w, statusOf(err), err.Error())
}

// statusOf maps the errors the packages return to HTTP statuses.
func statusOf(err error) int {
	switch {
	case errors.Is(err, recording.ErrExpired):
		return http.StatusGone
	case errors.Is(err, storage.ErrNotFound), errors.Is(err, runner.ErrNotFound), errors.Is(err, fs.ErrNotExist), errors.Is(err, note.ErrNoPrompt), errors.Is(err, note.ErrChatOff):
		return http.StatusNotFound
	case errors.Is(err, runner.ErrBusy), errors.Is(err, runner.ErrMoving), errors.Is(err, runner.ErrQueueFull):
		return http.StatusConflict
	case errors.Is(err, runner.ErrBacklogFull):
		return http.StatusTooManyRequests
	case errors.Is(err, runner.ErrOutOfHours), errors.Is(err, note.ErrForbidden), errors.Is(err, note.ErrNoteForbidden), errors.Is(err, note.ErrNotAssigned):
		return http.StatusForbidden
	case errors.Is(err, secret.ErrNoKey), errors.Is(err, keystore.ErrExists):
		return http.StatusConflict
	case errors.Is(err, runner.ErrReasonNeeded), errors.Is(err, hours.ErrInvalid), errors.Is(err, note.ErrInvalid), errors.Is(err, integration.ErrUnknown):
		return http.StatusBadRequest
	case errors.Is(err, runner.ErrNotInteractive), errors.Is(err, runner.ErrNotRunning), errors.Is(err, runner.ErrNoArgs), errors.Is(err, runner.ErrNoWorkspace), errors.Is(err, storage.ErrInvalidName), errors.Is(err, storage.ErrAgentProfile), errors.Is(err, storage.ErrModelResource), errors.Is(err, storage.ErrHarnessModel):
		return http.StatusBadRequest
	case errors.Is(err, hostrun.ErrUnknownHost), errors.Is(err, hostrun.ErrNoCommand), errors.Is(err, hostrun.ErrNoHosts):
		return http.StatusBadRequest
	case errors.Is(err, beszel.ErrOff):
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// storageNotFound is the not found error, named for the handlers that find nothing themselves.
var storageNotFound = storage.ErrNotFound

// queryInt reads an integer query parameter, or the fallback.
func queryInt(r *http.Request, name string, fallback int) int {
	if v, err := strconv.Atoi(r.URL.Query().Get(name)); err == nil {
		return v
	}
	return fallback
}
