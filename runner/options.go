package runner

import (
	"context"
	"time"

	"github.com/titpetric/task-ui/feature/artifacts"
	"github.com/titpetric/task-ui/feature/inventory/hostpath"
	"github.com/titpetric/task-ui/feature/recording"
	"github.com/titpetric/task-ui/feature/secret"
	"github.com/titpetric/task-ui/integration/git"
	"github.com/titpetric/task-ui/integration/ssh/keystore"
	"github.com/titpetric/task-ui/storage"
)

// Options configure the manager.
type Options struct {
	Runs      *storage.RunStorage
	Artifacts *storage.ArtifactStorage
	// Summaries are Claude's summaries of the runs; a run started again
	// under its ID drops its own. Nil keeps none.
	Summaries *storage.RunSummaryStorage
	Secrets   *secret.Store
	// SecretReads log which run got which secret. Nil logs none.
	SecretReads *storage.SecretReadStorage
	// Integrations add to a run what an integration has for its folder,
	// such as the Claude Code token. Nil adds nothing.
	Integrations Integrations
	// Agents keep the agent users' profiles: a run that names one gets its
	// endpoint and key. Nil adds nothing.
	Agents *storage.AgentStorage
	Git    *git.Git
	// Keys are the key folder: a run gets the SSH keys linked to the
	// role or the name of whoever started it, and its workspace's,
	// through an ssh agent of its own. Nil serves no key.
	Keys       *keystore.Local
	Recordings *recording.Store
	// ArtifactRoot is where a run writes its artifacts, one directory per
	// run, while it runs.
	ArtifactRoot string
	// ArtifactStore takes a run's artifacts when it ends, into the one tree
	// of every run's files. Nil keeps them in the run's directory.
	ArtifactStore *artifactstore.Store
	// Grace is how long a stopped process gets before SIGKILL.
	Grace time.Duration
	// AgentMemoryLimit caps a Claude run's process group; zero caps none.
	AgentMemoryLimit int64
	// KillTimeout bounds how long Run force waits for the previous run.
	KillTimeout time.Duration
	// Keep is how long a finished session stays attachable in memory
	// before the manager drops it; the row and the recording remain.
	Keep time.Duration
	// Now is the clock the hours gate reads. Nil is time.Now.
	Now func() time.Time
	// HostPaths maps the run's directory to the host's, for
	// TASK_UI_HOST_PWD, and HostData is the data directory on the host,
	// TASK_UI_HOST_DATA: a job's docker run -v goes to the host's daemon.
	HostPaths hostpath.Mounts
	HostData  string
	// ClaudeDir holds the live Claude Code sessions, a directory per
	// prompt run. Empty starts no resumable session.
	ClaudeDir string
	// Root is where the folders are, and Workspaces the directories under it
	// whose folder is a namespace: a run of a folder inside one names the
	// workspace in its environment, and its home project is the run's HOME.
	// Nil Workspaces knows none.
	Root       string
	Workspaces *storage.WorkspaceStorage
	// Users say what the user of a run may do, which the run reads in
	// TASK_UI_PERMISSIONS, so Claude in it knows. Nil leaves it out.
	Users *storage.UserStorage
	// UserSettings give a run the git identity its user set; nil leaves
	// git to fall back to the server's own.
	UserSettings *storage.UserSettingStorage
	// Backlog caps the runs that wait for a free slot; a start over it
	// answers ErrBacklogFull. Nil is the automatic length.
	Backlog *Backlog
	// Environment says how much of the server's environment a run
	// starts with. Nil passes the whole environment.
	Environment *Environment
	// APIURL returns the link of task-ui's API as a run reaches it; with
	// one, each run gets a token of its own in TASK_UI_RUN_TOKEN and the
	// link in TASK_UI_API, for task-ui get-secret. Nil sets neither.
	APIURL func() string
	// IssueToken mints an access token for an agent user's model proxy,
	// returning the token and the revoke that ends it. Nil proxies no
	// endpoint with the task-ui token.
	IssueToken func(userID, thread string) (string, func(), error)
	// Tooling returns the tools of the environment as TASK_UI_TOOLING,
	// one a line, which a run's Claude context reads; empty sets
	// nothing. Nil sets nothing either.
	Tooling func(ctx context.Context) string
}
