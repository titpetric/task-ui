// Package app is the composition root: it reads the configuration, opens
// the database, builds the runner, the scheduler, the API and the front
// end, and serves them. Nothing else imports it.
package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/killswitch"
)

// Config is the instance configuration. Every field comes from a TASK_UI_*
// environment variable, and a flag of the same meaning overrides it.
type Config struct {
	// Listen is the listen address. TASK_UI_LISTEN, -l.
	Listen string
	// Root is the workspace folder, the directory holding the folders
	// with jobs and the default workspace, internal. TASK_UI_WORKSPACE,
	// --workspace, default <data>/workspaces.
	Root string
	// Discover lists every directory under Root with something to run.
	// TASK_UI_DISCOVER, default true.
	Discover bool
	// Htpasswd is the password file, htpasswd style, read for sign in:
	// .htpasswd in the data directory, set by no variable.
	Htpasswd string
	// Import holds the role lists of an older configuration,
	// TASK_UI_ADMINS, TASK_UI_VIEWERS and TASK_UI_AGENT, which the first
	// start over a database applies to its users once; nil without any of them
	// set. Storage holds the roles after.
	Import *RoleImport
	// DataDir holds the database, the recordings, the artifacts, the
	// password file and the workspace folder. TASK_UI_DATA, --data,
	// default /data when it exists, else ./data.
	DataDir string
	// DB is the database DSN. TASK_UI_DB, default <data>/task-ui.db.
	DB string
	// SSHDir is the key folder, where every key of the instance lives.
	// TASK_UI_SSH_DIR, default /keys when it exists, else ./keys.
	SSHDir string
	// HostData is the data directory as the host's docker daemon sees
	// it, for a run's docker run -v. TASK_UI_HOST_DATA; empty reads the
	// mounts of the container task-ui runs in.
	HostData string
	// SessionTTL is how far ahead of its last use a session stays valid.
	// TASK_UI_SESSION_TTL, default 7d.
	SessionTTL time.Duration
	// SessionMax is the ceiling an extended session cannot pass, from the
	// sign in. TASK_UI_SESSION_MAX, default 30d; at or below SessionTTL
	// nothing slides.
	SessionMax time.Duration
	// Keep is how long a finished run stays attachable in memory.
	// TASK_UI_KEEP, default 15m.
	Keep time.Duration
	// Grace is how long a stopped process gets before the kill.
	// TASK_UI_GRACE, default 10s.
	Grace time.Duration
	// ComposeProject is the docker compose project task-ui runs in, whose
	// compose up and down ask first on the actions bar.
	// TASK_UI_COMPOSE_PROJECT; empty reads the compose label of the
	// container task-ui runs in, if it runs in one.
	ComposeProject string
	// URL is the public base link of the instance, such as
	// https://task.example.com, without a trailing slash: the links to
	// copy on a page start with it. TASK_UI_URL; empty derives it
	// from each request, through the proxy's forwarded headers.
	URL string
	// ArtifactHistory is how many versions the artifact history keeps
	// before it squashes to one. TASK_UI_ARTIFACT_HISTORY, default 50; 0
	// keeps every version.
	ArtifactHistory int
	// AgentMemoryLimit caps a Claude process group's resident memory, a
	// prompt's, the Notes agent's or a live thread's. TASK_UI_AGENT_MEM_LIMIT,
	// default 6GiB, off or 0 for none.
	AgentMemoryLimit int64
	// Now pins the clock the hours gate and the pages read, for the
	// screenshot scripts. TASK_UI_NOW, RFC 3339. Empty is the real time.
	Now time.Time
	// PrintBuildInfo prints the build and exits. -v.
	PrintBuildInfo bool
}

// Clock returns the clock: the pinned time, or the real one.
func (c *Config) Clock() func() time.Time {
	if c.Now.IsZero() {
		return time.Now
	}
	now := c.Now
	return func() time.Time { return now }
}

// timeZone names a time's zone and offset as the Instance page shows it.
func timeZone(t time.Time) string {
	name, _ := t.Zone()
	if loc := t.Location().String(); loc != "Local" && loc != name {
		name = loc + ", " + name
	}
	if name == "UTC" {
		return name
	}
	if name == "" || strings.HasPrefix(name, "+") || strings.HasPrefix(name, "-") {
		return "UTC" + t.Format("-07:00")
	}
	return name + " (UTC" + t.Format("-07:00") + ")"
}

func env(name, fallback string) string {
	if value, ok := os.LookupEnv(name); ok && value != "" {
		return value
	}
	return fallback
}

// csv splits a comma separated list, trimmed, empties dropped.
func csv(text string) []string {
	var result []string
	for _, item := range strings.Split(text, ",") {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func envBool(name string, fallback bool) bool {
	if parsed, err := strconv.ParseBool(os.Getenv(name)); err == nil {
		return parsed
	}
	return fallback
}

func envDuration(name string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return d, nil
}

// gone names the variables of an older layout, which task-ui refuses at start.
var gone = map[string]string{
	"TASK_UI_ROOT":     "the folders live in TASK_UI_WORKSPACE, by default <data>/workspaces: move them there and unset TASK_UI_ROOT",
	"TASK_UI_HTPASSWD": "the password file is <data>/.htpasswd: move it there and unset TASK_UI_HTPASSWD",
}

// NewConfig reads the environment and the command line flags.
func NewConfig(args []string) (*Config, error) {
	return NewConfigAt("/", args)
}

// NewConfigAt reads the configuration as NewConfig does, with the
// default data and key folders under base: base/data and base/keys when
// they exist, else ./data and ./keys.
func NewConfigAt(base string, args []string) (*Config, error) {
	for _, name := range model.SortedKeys(gone) {
		if _, ok := os.LookupEnv(name); ok {
			return nil, fmt.Errorf("%s is not read: %s", name, gone[name])
		}
	}
	cfg := &Config{
		Listen:   env("TASK_UI_LISTEN", ":3000"),
		Root:     serverRoot(),
		Discover: envBool("TASK_UI_DISCOVER", true),
		Import:   roleImport(),
		DataDir:  env("TASK_UI_DATA", existing(filepath.Join(base, "data"), "data")),
		DB:       env("TASK_UI_DB", ""),
		SSHDir:   env("TASK_UI_SSH_DIR", existing(filepath.Join(base, "keys"), "keys")),
		HostData: env("TASK_UI_HOST_DATA", ""),

		ComposeProject: env("TASK_UI_COMPOSE_PROJECT", ""),
		URL:            strings.TrimRight(strings.TrimSpace(env("TASK_UI_URL", "")), "/"),
	}
	var err error
	if cfg.SessionTTL, err = envDuration("TASK_UI_SESSION_TTL", 7*24*time.Hour); err != nil {
		return nil, err
	}
	if cfg.SessionMax, err = envDuration("TASK_UI_SESSION_MAX", 30*24*time.Hour); err != nil {
		return nil, err
	}
	if cfg.Keep, err = envDuration("TASK_UI_KEEP", 15*time.Minute); err != nil {
		return nil, err
	}
	if cfg.Grace, err = envDuration("TASK_UI_GRACE", 10*time.Second); err != nil {
		return nil, err
	}
	if cfg.ArtifactHistory, err = envInt("TASK_UI_ARTIFACT_HISTORY", 50); err != nil {
		return nil, err
	}
	if cfg.AgentMemoryLimit, err = envSize("TASK_UI_AGENT_MEM_LIMIT", 6<<30); err != nil {
		return nil, err
	}
	if value := os.Getenv("TASK_UI_NOW"); value != "" {
		if cfg.Now, err = time.Parse(time.RFC3339, value); err != nil {
			return nil, fmt.Errorf("TASK_UI_NOW: %w", err)
		}
	}

	flags := pflag.NewFlagSet("task-ui", pflag.ContinueOnError)
	flags.StringVarP(&cfg.Listen, "listen", "l", cfg.Listen, "Listen address (TASK_UI_LISTEN)")
	flags.StringVar(&cfg.Root, "workspace", cfg.Root, "Workspace folder holding the folders, default <data>/workspaces (TASK_UI_WORKSPACE)")
	flags.StringVar(&cfg.DataDir, "data", cfg.DataDir, "Data directory: database, password file, workspaces (TASK_UI_DATA)")
	flags.BoolVarP(&cfg.PrintBuildInfo, "version", "v", false, "Print build info")
	if err := flags.Parse(args); err != nil {
		return nil, err
	}
	return cfg, cfg.Validate()
}

// serverRoot reads TASK_UI_WORKSPACE, empty inside a run where it names the run's workspace.
func serverRoot() string {
	if os.Getenv("TASK_UI_RUN_ID") != "" {
		return ""
	}
	return env("TASK_UI_WORKSPACE", "")
}

// existing returns dir for a directory, else the fallback.
func existing(dir, fallback string) string {
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	return fallback
}

// Validate fills the derived defaults and checks the workspace folder:
// the default one, under the data directory, it makes.
func (c *Config) Validate() error {
	if c.Root == "" {
		if c.DataDir == "" {
			return errors.New("TASK_UI_DATA: a data directory is needed for the workspace folder")
		}
		c.Root = c.WorkspacesDir()
		if err := os.MkdirAll(c.Root, 0o755); err != nil {
			return fmt.Errorf("TASK_UI_WORKSPACE: %w", err)
		}
	}
	if info, err := os.Stat(c.Root); err != nil || !info.IsDir() {
		return fmt.Errorf("TASK_UI_WORKSPACE: %s is not a directory", c.Root)
	}
	if c.Htpasswd == "" {
		c.Htpasswd = filepath.Join(c.DataDir, ".htpasswd")
	}
	if c.DB == "" {
		c.DB = filepath.Join(c.DataDir, "task-ui.db")
	}
	if c.SessionTTL <= 0 {
		return errors.New("TASK_UI_SESSION_TTL: must be positive")
	}
	return nil
}

// WorkspacesDir is the default workspace folder, under the data directory.
func (c *Config) WorkspacesDir() string {
	return filepath.Join(c.DataDir, "workspaces")
}

// RecordingsDir is where the recordings go.
func (c *Config) RecordingsDir() string {
	return filepath.Join(c.DataDir, "recordings")
}

// MeetingsDir is where each participant's speech is kept, a PCM file per room and user.
func (c *Config) MeetingsDir() string {
	return filepath.Join(c.DataDir, "meetings")
}

// ClaudeDir is where each live Claude Code session keeps its transcript, one directory per prompt run.
func (c *Config) ClaudeDir() string {
	return filepath.Join(c.DataDir, "claude")
}

// RunStateFile returns the path a running instance marks itself with.
func (c *Config) RunStateFile() string {
	return filepath.Join(c.DataDir, "run.state")
}

// ArtifactTree is the tree every run's artifacts go into, a git repository.
func (c *Config) ArtifactTree() string {
	return filepath.Join(c.ArtifactsDir(), "tree")
}

// ArtifactsDir is DataDir/artifacts, the tree a run writes into through $TASK_UI_ARTIFACTS and the artifact store commits.
func (c *Config) ArtifactsDir() string {
	return filepath.Join(c.DataDir, "artifacts")
}

// ModulesDir is DataDir/modules, where the binary's modules extract to and the first directory walked for a modinfo.php; the workspace folder is walked after it.
func (c *Config) ModulesDir() string {
	return filepath.Join(c.DataDir, "modules")
}

// envSize reads a byte size, with "off" or "0" for none.
func envSize(name string, fallback int64) (int64, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	if value == "0" || strings.EqualFold(value, "off") {
		return 0, nil
	}
	n, err := killswitch.ParseSize(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return n, nil
}

// envInt reads a whole number from the environment, or the fallback.
func envInt(name string, fallback int) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s: %q is not a whole number", name, value)
	}
	return n, nil
}
