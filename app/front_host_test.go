package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/event"
	"github.com/titpetric/task-ui/feature/artifacts"
	"github.com/titpetric/task-ui/feature/inventory/hostinfo"
	"github.com/titpetric/task-ui/feature/workflow"
	"github.com/titpetric/task-ui/integration/beszel"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/phpfront"
)

// catalogue is the folders a test serves.
type catalogue []*folder.Folder

func (c catalogue) List() []*folder.Folder { return c }

func (c catalogue) Find(id string) *folder.Folder {
	for _, f := range c {
		if f.ID == id {
			return f
		}
	}
	return nil
}

// The artifact tree lists tools/ to every reader and a threads/<id>/ folder to the thread's reader alone.
func TestFrontHost_TreeThreads(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, dir := range []string{"threads/th1", "threads/th2", "tools"} {
		assert.NoError(t, os.MkdirAll(filepath.Join(root, dir), 0o755))
	}
	host := &FrontHost{
		Artifacts:     &artifactstore.Store{Dir: root},
		ThreadVisible: func(_ context.Context, id string) bool { return id == "th1" },
	}
	ctx := context.Background()

	rootItems := host.Tree(ctx, "")
	assert.Len(t, rootItems, 2, "threads and tools")
	threads := host.Tree(ctx, "threads")
	assert.Len(t, threads, 1)
	assert.Equal(t, "th1", threads[0].Name)
	assert.Nil(t, host.Tree(ctx, "threads/th2"))
	assert.NotNil(t, host.Tree(ctx, "threads/th1"))

	hidden := &FrontHost{Artifacts: &artifactstore.Store{Dir: root}}
	assert.Len(t, hidden.Tree(ctx, "threads"), 0)
}

// Whoami is the name the Guard resolved; nobody signed in is "".
// TestFrontHost_Readme reads README.md in any case, and nothing from a directory without one.
func TestFrontHost_Readme(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	host := &FrontHost{}
	assert.Equal(t, "", host.Readme(t.Context(), dir))
	assert.Equal(t, "", host.Readme(t.Context(), ""))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "readme.md"), []byte("# Hi\n"), 0o644))
	assert.Equal(t, "# Hi\n", host.Readme(t.Context(), dir))
}

// TestFrontTime holds the stamp Task\Clock reads: a zone name, never a numeric one.
func TestFrontTime(t *testing.T) {
	t.Parallel()
	at, err := time.Parse(time.RFC3339, "2026-11-27T20:57:57+01:00")
	assert.NoError(t, err)
	assert.Equal(t, "2026-11-27 19:57:57 +0000 UTC", frontTime(at))
	assert.Equal(t, "", frontTime(time.Time{}))
}

func TestFrontHost_Whoami(t *testing.T) {
	t.Parallel()

	host := &FrontHost{}
	assert.Equal(t, "", host.Whoami(context.Background()))

	ctx := access.WithUser(context.Background(), &model.User{Name: "ops"})
	assert.Equal(t, "ops", host.Whoami(ctx))
}

// Folders is the catalogue with each folder's jobs, and a job holds what a
// gate reads: its kind and its own allow list.
func TestFrontHost_Folders(t *testing.T) {
	t.Parallel()

	assert.Empty(t, (&FrontHost{}).Folders(context.Background()))

	host := &FrontHost{Catalogue: catalogue{{
		ID: "infra", Title: "Infra", Dir: "/src/infra",
		Jobs: []*folder.Job{{Name: "build"}, {Name: "test", Allow: []string{"ann"}}},
	}}}
	found := host.Folders(context.Background())
	assert.Len(t, found, 1)
	assert.Equal(t, "infra", found[0].ID)
	assert.Equal(t, "Infra", found[0].Title)
	assert.Equal(t, "/src/infra", found[0].Dir)
	assert.Len(t, found[0].Jobs, 2)
	assert.Equal(t, "build", found[0].Jobs[0].Name)
	assert.Equal(t, "test", found[0].Jobs[1].Name)
	assert.Equal(t, []string{"ann"}, found[0].Jobs[1].Allow)
}

// The directories of a tree are read in one call, keyed by ID: the
// catalogue's list is indexed once, so a tree of fifty rows costs one scan.
// An ID the layout places nowhere is left out of the map; no key is set to the
// empty string.
func TestFrontHost_FolderDirs(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	workspaces := []string{"malta"}

	assert.Empty(t, (&FrontHost{}).FolderDirs(ctx, []string{"infra"}, workspaces))

	host := &FrontHost{Catalogue: catalogue{{ID: "infra", Dir: "/src/infra"}, {ID: "bare"}}}
	found := host.FolderDirs(ctx, []string{"infra", "bare", "nowhere", ""}, workspaces)
	assert.Len(t, found, 1)
	assert.Equal(t, "/src/infra", found["infra"])

	// A folder the catalogue holds with no directory measured is no key
	// either, and neither is the empty ID the chrome's list may hold.
	_, ok := found["bare"]
	assert.False(t, ok, "a folder with no directory is left out")
	_, ok = found[""]
	assert.False(t, ok, "an empty ID is asked of nobody")

	// An ID no folder holds is the layout's, and the batch answers what
	// FolderDir answers for it: one rule, read once for the whole tree.
	rooted := &FrontHost{Root: "/root", Catalogue: host.Catalogue}
	batched := rooted.FolderDirs(ctx, []string{"infra", "malta/deploy"}, workspaces)
	assert.Equal(t, "/src/infra", batched["infra"])
	assert.Equal(t, rooted.FolderDir(ctx, "malta/deploy", workspaces), batched["malta/deploy"])
	assert.NotEmpty(t, batched["malta/deploy"])
}

// Running is empty without a runner, which is a test instance.
func TestFrontHost_Running(t *testing.T) {
	t.Parallel()

	assert.Empty(t, (&FrontHost{}).Running(context.Background()))
}

// Flows is empty without a workflow runner, and empty from a runner that
// holds nothing: no workflow is marked running off the rows either way.
func TestFrontHost_Flows(t *testing.T) {
	t.Parallel()

	assert.Empty(t, (&FrontHost{}).Flows(context.Background()))
	assert.Empty(t, (&FrontHost{Workflows: &workflow.Runner{}}).Flows(context.Background()))
}

// Dirty is 0 without git or a root, so a page draws no count.
func TestFrontHost_Dirty(t *testing.T) {
	t.Parallel()

	host := &FrontHost{}
	assert.Equal(t, 0, host.Dirty(context.Background(), "/src/infra"))
	assert.Equal(t, 0, host.Dirty(context.Background(), ""))
}

// Rules returns the file in order, with the path lists it decides. Only that
// decision is ported out of permission/.
func TestFrontHost_Rules(t *testing.T) {
	t.Parallel()

	rules := (&FrontHost{}).Rules(context.Background())
	assert.NotEmpty(t, rules.Sections)
	assert.NotEmpty(t, rules.Rules)
	assert.NotEmpty(t, rules.Permissions)

	assert.True(t, slices.Contains(rules.Paths, "user/all"), "paths hold the all rules")
	assert.True(t, slices.Contains(rules.Paths, "user/edit"))
	assert.True(t, slices.Contains(rules.Checks, "user/edit"))
	assert.False(t, slices.Contains(rules.Checks, "user/all"), "a check never names an all rule")
	assert.True(t, slices.Contains(rules.Checks, "run"), "an application permission is a check")

	// The titles are the file's, so a page draws what `config/permissions.yml` says.
	assert.True(t, slices.ContainsFunc(rules.Sections, func(r phpfront.Rule) bool {
		return r.Key == "note" && r.Title == "Notes"
	}))
}

// Publish names the event off the payload, so a label follows the same stream
// the Go pages publish on.
func TestFrontHost_Publish(t *testing.T) {
	t.Parallel()

	assert.NoError(t, (&FrontHost{}).Publish(context.Background(), "notes", nil), "no bus is not a failure")

	bus := event.NewBus()
	events, done := bus.Subscribe("notes")
	defer done()

	host := &FrontHost{Events: bus}
	assert.NoError(t, host.Publish(context.Background(), "notes", map[string]any{"event": "note", "id": "01hz"}))

	got := <-events
	assert.Equal(t, "note", got.Name)
}

// An instance with no Beszel integration answers the Inventory page's unset
// state, which the page draws in place of an empty list. A host nobody
// monitors answers not found.
func TestFrontHost_Inventory(t *testing.T) {
	t.Parallel()

	host := &FrontHost{}
	assert.True(t, host.Inventory(context.Background(), true, nil, nil).Off)

	facts := host.HostFacts(context.Background(), "web1", true, nil, nil)
	assert.False(t, facts.Found)
	assert.Equal(t, beszel.ErrOff.Error(), facts.Error)
}

// A host an ssh login reaches is up, and its snapshot fills the missing measures.
func TestApplySSH(t *testing.T) {
	t.Parallel()
	system := &beszel.System{}
	facts := &hostinfo.Facts{Metrics: hostinfo.Metrics{
		CPUs: 8, Uptime: 2 * time.Hour, CPU: 12.5,
		MemoryTotal: 32, MemoryUsed: 16, MemoryPercent: 50,
		DiskTotal: 100, DiskUsed: 25, DiskPercent: 25, OK: true,
	}}
	applySSH(system, facts, "debian@10.0.0.2")
	assert.Equal(t, "up", system.Status)
	assert.True(t, system.Up())
	assert.Equal(t, 8, system.CPUs())
	assert.Equal(t, 12.5, system.Info.CPU)
	assert.Equal(t, 50.0, system.Info.Memory)
	assert.Equal(t, 25.0, system.Info.Disk)
	assert.NotNil(t, system.Stats)
	assert.Equal(t, 32.0, system.Stats.Memory)
	assert.Equal(t, 25.0, system.Stats.DiskUsed)
}

// A page's own inventory is a host whatever the hub says: an address the hub
// reports is left to the hub's own system, and one it says nothing of becomes
// a host named the way the page names it.
func TestUnreported(t *testing.T) {
	t.Parallel()

	systems := []beszel.System{{ID: "sys1", Name: "web1", Host: "10.0.0.1"}}
	held := map[string]string{"10.0.0.1": "web1", "10.0.0.2": "box", "10.0.0.3": ""}
	out := unreported(systems, held)

	// The names order them, and a row with no name reads as its address.
	assert.Len(t, out, 2)
	assert.Equal(t, "10.0.0.3", out[0].Name)
	assert.Equal(t, "10.0.0.2", out[1].Host)
	assert.Equal(t, "box", out[1].Name)
	assert.Len(t, unreported(systems, nil), 0)
}

// Reach needs a prober, and an address is named.
func TestFrontHost_Reach(t *testing.T) {
	t.Parallel()

	host := &FrontHost{}
	assert.Equal(t, "", host.Reach(context.Background(), "10.0.0.2"))
	assert.Equal(t, "", host.Reach(context.Background(), ""))
}

// ReachAs needs a prober too, whatever user the page names.
func TestFrontHost_ReachAs(t *testing.T) {
	t.Parallel()

	host := &FrontHost{}
	assert.Equal(t, "", host.ReachAs(context.Background(), "10.0.0.2", "root"))
	assert.Equal(t, "", host.ReachAs(context.Background(), "", "root"))
}

// frontUptime words how long a host has run: days past two, else hours past
// two, else minutes.
func TestFrontUptime(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "3 days", frontUptime(72*time.Hour))
	assert.Equal(t, "2 days", frontUptime(48*time.Hour))
	assert.Equal(t, "47 hours", frontUptime(47*time.Hour))
	assert.Equal(t, "2 hours", frontUptime(2*time.Hour))
	assert.Equal(t, "119 minutes", frontUptime(119*time.Minute))
	assert.Equal(t, "0 minutes", frontUptime(0))
}

// The host satisfies the interface it is handed to, which keeps the binding
// list and the host in step.
var _ phpfront.Host = &FrontHost{}

// The Instance page names the instance, and words its uptime from when the
// process started on every request: the figure moves with the page and is not
// frozen at the start the configuration was built with.
func TestFrontHost_Instance(t *testing.T) {
	t.Parallel()

	started := time.Date(2026, 11, 18, 13, 5, 39, 0, time.UTC)
	host := &FrontHost{
		Config:  &phpfront.Instance{ID: "01kj4m2p0rq7s8t9vwa3xyzabc", Started: "2026-11-18 14:05:39 CET"},
		Started: started,
		Now:     func() time.Time { return started.Add(4*time.Hour + 7*time.Minute) },
	}
	found := host.Instance(context.Background(), false)
	assert.Equal(t, "01kj4m2p0rq7s8t9vwa3xyzabc", found.ID)
	assert.Equal(t, "2026-11-18 14:05:39 CET", found.Started)
	assert.Equal(t, "4h 7m", found.Uptime)

	// A host with no start time, as a bare test host has none, words none.
	assert.Equal(t, "", (&FrontHost{}).Instance(context.Background(), false).Uptime)
}
