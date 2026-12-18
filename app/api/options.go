package api

import (
	"context"
	"time"

	"github.com/titpetric/task-ui/event"
	"github.com/titpetric/task-ui/feature/artifacts"
	"github.com/titpetric/task-ui/feature/inventory/hostrun"
	"github.com/titpetric/task-ui/feature/note"
	"github.com/titpetric/task-ui/feature/recording"
	"github.com/titpetric/task-ui/feature/secret"
	"github.com/titpetric/task-ui/feature/voice/stt"
	"github.com/titpetric/task-ui/feature/workflow"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/integration/beszel"
	"github.com/titpetric/task-ui/integration/claude"
	"github.com/titpetric/task-ui/integration/git"
	"github.com/titpetric/task-ui/integration/ssh/keystore"
	"github.com/titpetric/task-ui/internal/envfile"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/internal/retention"
	"github.com/titpetric/task-ui/phpfront"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// Options are what the handlers work with.
type Options struct {
	Users *storage.UserStorage
	// Agents keep the harness, endpoint and system prompt of an agent user;
	// nil answers their routes with 404.
	Agents         *storage.AgentStorage
	ModelResources *storage.ModelResourceStorage
	HarnessModels  *storage.HarnessModelStorage
	Harnesses      *storage.HarnessStorage
	Projects       *storage.ProjectStorage
	// Workspaces are the directories the projects may clone inside,
	Workspaces *storage.WorkspaceStorage
	Runs       RunStore
	Artifacts  *storage.ArtifactStorage
	// ArtifactStore is the tree of the files the runs leave.
	ArtifactStore *artifactstore.Store
	Schedules     *storage.ScheduleStorage
	Secrets       *secret.Store
	// UserSettings keeps the values a user's own pages open with; nil
	// answers their routes with 404.
	UserSettings *storage.UserSettingStorage
	// SecretReads log which run got which secret. Nil lists no reads.
	SecretReads *storage.SecretReadStorage
	// FolderRefs find the rows that name a folder, which a move leaves.
	FolderRefs *storage.FolderRefStorage

	Workflows    *storage.WorkflowStorage
	WorkflowRuns *storage.WorkflowRunStorage
	// Flows runs the workflows.
	Flows *workflow.Runner
	// Events is the bus /sse/{topic} streams from.
	Events *event.Bus

	Runner    *runner.Manager
	Catalogue folder.Catalogue
	// Steps is the catalogue a workflow step picks its folder from: every
	// folder with a job, the ones the workspace and project settings hide
	// too, as the workflow editor lists them. A run start resolves its
	// folder through it as well. Nil picks from Catalogue.
	Steps folder.Catalogue
	Git   *git.Git
	// Keys are the key folder: every key of the instance and its
	// workspaces.
	Keys       *keystore.Local
	Env        *envfile.Store
	Recordings *recording.Store
	// Cleaner holds the Data retention rules; nil turns their route off.
	Cleaner *retention.Cleaner
	// Root is the folder that holds cloned projects.
	Root string
	// Data is the instance's data directory, where the context repositories are kept.
	Data string
	// Board is the notes board and the chat; nil turns them off.
	Board *note.Board
	// Integrations keep the integrations' settings, and Hosts reads what
	// Beszel reports of a host. HostRows is the inventory itself, the list
	// the Inventory page keeps and writes; nil answers the hub alone.
	Integrations *integration.Store
	Hosts        *beszel.Inventory
	HostRows     *storage.HostStorage
	// STT transcribes a dictated clip on this machine; nil answers the
	// transcribe route with 503 and the button keeps the clip instead.
	STT *stt.Service
	// HostRuns start the runs of @host:<host>, a command on hosts of the
	// inventory. Nil runs on no host.
	HostRuns *hostrun.Starter
	// AddUser puts a new user in the password file; nil leaves users to
	// the file and task-ui passwd.
	AddUser func(ctx context.Context, name, password string) error
	// RemoveUser takes a user out of the password file and storage at
	// once; nil leaves removing to the file.
	RemoveUser func(ctx context.Context, name string) error
	// Tokens keep the tokens clients sign in with; a user's MCP token
	// is one. Nil turns MCP access from the settings off.
	Tokens *storage.UserAuthTokenStorage
	// Now is the clock a token's expiry starts from; nil is the real
	// time.
	Now func() time.Time
	// Summaries keep Claude's summary of each run that has one.
	Summaries *storage.RunSummaryStorage
	// Summarizer writes the summary of a run on the hosts with Claude.
	Summarizer *claude.Summarizer
	// Version is the task-ui an export names in its manifest.
	Version string
	// ExportWorkFactor is the scrypt work factor of an export's
	// passphrase, log2 of N; zero is age's default.
	ExportWorkFactor int
	// Tools keep the tools the Instance page found in the PATH, checked
	// on demand; nil turns the check routes off.
	Tools *storage.ToolStorage
	// Sidebar is the sidebar's top block, which /settings/sidebar
	// reorders; nil turns that route off.
	Sidebar *storage.SidebarStorage
	// Modules are the plugins written in PHP; nil turns the module
	// routes off.
	Modules *phpfront.Manager
	// Telemetry is the tracer's settings; nil turns that route off.
	Telemetry Telemetry
	// Search is the documentation and job target index; nil turns the search routes off.
	Search *storage.SearchStorage
	// Index starts the search index in the background.
	Index func(ctx context.Context) error
}
