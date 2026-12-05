package folder

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// tree is the projects directory of the default workspace under a root.
func tree(root string, path ...string) string {
	return filepath.Join(append([]string{root, "tree"}, path...)...)
}

// project makes a project's directory, its checkout and its context, and
// returns the checkout.
func project(root, workspace, name string) string {
	rootDir := filepath.Join(root, workspace, "tree", filepath.FromSlash(name))
	_ = os.MkdirAll(filepath.Join(rootDir, "agent-data"), 0o755)
	_ = os.MkdirAll(filepath.Join(rootDir, "tree"), 0o755)
	return filepath.Join(rootDir, "tree")
}

// projectFiles makes a project and writes its files, returning the checkout.
func projectFiles(root, workspace, name string, files map[string]string) string {
	dir := project(root, workspace, name)
	for path, body := range files {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, filepath.FromSlash(path))), 0o755)
		_ = os.WriteFile(filepath.Join(dir, filepath.FromSlash(path)), []byte(body), 0o644)
	}
	return dir
}

func TestDiscovery(t *testing.T) {
	root := t.TempDir()
	projectFiles(root, "", "infra", map[string]string{
		"atkins.yml":    "name: Infra\njobs:\n  plan: echo plan\n",
		"Taskfile.yml":  "tasks:\n  other:\n    desc: Other\n",
		".hidden/x.txt": "x",
	})
	projectFiles(root, "", "web site", map[string]string{"Taskfile.yml": "tasks:\n  build:\n    desc: Build\n"})
	projectFiles(root, "", "empty", map[string]string{"README.md": "nothing"})
	projectFiles(root, "", "elsewhere", map[string]string{"jobs.yml": "jobs:\n  sync:\n    desc: Sync\n"})
	write(t, filepath.Join(root, "tree", "Taskfile.yml"), "tasks:\n  root:\n    desc: Root\n")

	d := &Discovery{
		Root:     root,
		Discover: true,
		Config: []Config{
			{ID: "web", Path: "tree/web site/tree", Title: "Website", Allow: []string{"ops"}, Command: "make", Jobs: map[string][]string{"build": {"admin"}}},
			{ID: "sync", Path: "tree/elsewhere/tree/jobs.yml"},
			{ID: "ghost", Path: "ghost"},
			{ID: "holder", Path: "tree/empty/tree"},
		},
	}
	list := d.List()

	ids := []string{}
	for _, f := range list {
		ids = append(ids, f.ID)
	}
	slices.Sort(ids)
	if want := []string{"ghost", "holder", "infra", "sync", "web"}; !slices.Equal(ids, want) {
		t.Fatalf("folders: got %v, want %v", ids, want)
	}

	infra := d.Find("infra")
	if len(infra.Sources) != 1 || infra.Sources[0].Kind != "atkins" || infra.Job("plan") == nil || infra.Job("other") != nil {
		t.Fatalf("infra: %+v", infra)
	}
	if infra.Dir != project(root, "", "infra") {
		t.Fatalf("infra lives at its checkout: %s", infra.Dir)
	}
	web := d.Find("web")
	if web.Title != "Website" || !slices.Equal(web.Allow, []string{"ops"}) || !slices.Equal(web.Job("build").Command, []string{"make", "build"}) {
		t.Fatalf("web overrides not applied: %+v", web)
	}
	if !slices.Equal(web.Job("build").Allow, []string{"admin"}) {
		t.Fatalf("job allow not applied: %+v", web.Job("build"))
	}
	if sync := d.Find("sync"); sync == nil || sync.Job("sync") == nil {
		t.Fatalf("configured file folder missing: %+v", sync)
	}
	if ghost := d.Find("ghost"); ghost == nil || ghost.Error == "" {
		t.Fatalf("configured folder that is not there: %+v", ghost)
	}
	// A directory with nothing to run of its own holds folders: no error.
	if holder := d.Find("holder"); holder == nil || holder.Error != "" {
		t.Fatalf("configured directory with nothing to run: %+v", holder)
	}
	if d.Find("nope") != nil {
		t.Fatal("missing folder found")
	}

	quiet := &Discovery{Root: root, Discover: false}
	if len(quiet.List()) != 0 {
		t.Fatal("discovery off still listed folders")
	}
}

// A project row names its directory by its ID alone: a project of _ under
// <root>/tree, one of a named workspace under <root>/<ws>/tree.
func TestDiscovery_ConfiguredDirs(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(project(root, "", "infra"), "atkins.yml"), "jobs:\n  plan: echo plan\n")
	write(t, filepath.Join(project(root, "malta", "deploy"), "atkins.yml"), "jobs:\n  up: echo up\n")

	d := &Discovery{Root: root, Discover: false, Workspaces: []Config{{ID: "_"}, {ID: "malta"}}, Config: []Config{{ID: "infra", Title: "Infra"}, {ID: "malta/deploy", Title: "Deploy"}}}
	if f := d.Find("infra"); f == nil || f.Dir != project(root, "", "infra") || f.Job("plan") == nil {
		t.Fatalf("infra: %+v", f)
	}
	if f := d.Find("malta/deploy"); f == nil || f.Dir != project(root, "malta", "deploy") || f.Job("up") == nil {
		t.Fatalf("malta/deploy: %+v", f)
	}
}

// Discovery goes deep: it lists a nested folder with a pipeline file
// at its path, in tree order. Under a pipeline folder the build files of
// a source tree are not folders; under a plain folder they are.
func TestDiscovery_Tree(t *testing.T) {
	root := t.TempDir()
	projectFiles(root, "", "services", map[string]string{
		"api/atkins.yml":              "jobs:\n  deploy: echo api\n",
		"api/edge/atkins.yml":         "jobs:\n  deploy: echo edge\n",
		"api/internal/Makefile":       "build:\n\tgo build\n",
		"api/cmd/tool/Makefile":       "build:\n\tgo build\n",
		"node_modules/dep/atkins.yml": "jobs:\n  x: echo x\n",
	})
	write(t, filepath.Join(root, "tree", "services.broken-20260101-120000.000", "atkins.yml"), "jobs:\n  x: echo x\n")

	d := &Discovery{Root: root, Discover: true}
	ids := []string{}
	for _, f := range d.List() {
		ids = append(ids, f.ID)
	}
	// services has nothing to run, but holds folders that do: the listing
	// shows it as their top level folder, the sidebar's section for them.
	if want := []string{"services", "services/api", "services/api/edge"}; !slices.Equal(ids, want) {
		t.Fatalf("tree: got %v, want %v", ids, want)
	}
	edge := d.Find("services/api/edge")
	if edge == nil || edge.Name() != "edge" || edge.Depth() != 2 || edge.Parent() != "services/api" || edge.Job("deploy") == nil {
		t.Fatalf("edge: %+v", edge)
	}
	if api := d.Find("services/api"); api.Depth() != 1 || api.Parent() != "services" || api.Name() != "api" {
		t.Fatalf("api: %+v", api)
	}
	if top := d.Find("services"); top.Depth() != 0 || top.Parent() != "" || top.Dir != project(root, "", "services") {
		t.Fatalf("services: %+v", top)
	}

	// A plain project: the build files are folders, as deep as they go.
	plain := t.TempDir()
	projectFiles(plain, "", "lib", map[string]string{
		"Makefile":              "build:\n\tgo build\n",
		"sub/scripts/run.sh":    "# Run\n",
		"sub/deeper/atkins.yml": "jobs:\n  x: echo x\n",
	})
	ids = ids[:0]
	for _, f := range (&Discovery{Root: plain, Discover: true}).List() {
		ids = append(ids, f.ID)
	}
	if want := []string{"lib", "lib/sub", "lib/sub/deeper"}; !slices.Equal(ids, want) {
		t.Fatalf("plain tree: got %v, want %v", ids, want)
	}
}

// Each workspace's context is a folder, agent-data for _ and <ws>/agent-data,
// listed with or without something to run; its projects live under tree and
// take the ID <ws>/<project>. Nothing beside the context and the tree lists.
func TestDiscovery_Workspaces(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "agent-data", "README.md"), "the default workspace's context, empty")
	projectFiles(root, "", "infra", map[string]string{"atkins.yml": "jobs:\n  plan: echo plan\n"})
	write(t, filepath.Join(root, "malta", "agent-data", "atkins.yml"), "jobs:\n  setup: echo setup\n")
	write(t, filepath.Join(root, "malta", "agent-data", ".atkins", "skills", "git.yml"), "jobs:\n  pull: git pull\n")
	projectFiles(root, "malta", "deploy", map[string]string{"atkins.yml": "jobs:\n  up: echo up\n"})
	write(t, filepath.Join(project(root, "malta", "deploy"), "web", "atkins.yml"), "jobs:\n  ship: echo ship\n")
	write(t, filepath.Join(root, "malta", "notes", "atkins.yml"), "jobs:\n  x: echo x\n")
	write(t, filepath.Join(root, "other", "atkins.yml"), "jobs:\n  x: echo x\n")

	d := &Discovery{Root: root, Discover: true, Workspaces: []Config{{ID: "_"}, {ID: "malta"}}}
	ids := []string{}
	for _, f := range d.List() {
		ids = append(ids, f.ID)
	}
	if want := []string{"agent-data", "infra", "malta", "malta/agent-data", "malta/deploy", "malta/deploy/web"}; !slices.Equal(ids, want) {
		t.Fatalf("folders: got %v, want %v", ids, want)
	}
	if home := d.Find("malta/agent-data"); home == nil || home.Dir != filepath.Join(root, "malta", "agent-data") || home.Job("setup") == nil || home.Depth() != 1 {
		t.Fatalf("malta/agent-data: %+v", home)
	}
	if home := d.Find("agent-data"); home == nil || home.Dir != filepath.Join(root, "agent-data") || len(home.Jobs) != 0 {
		t.Fatalf("agent-data: %+v", home)
	}
	if ws := d.Find("malta"); ws == nil || ws.Dir != filepath.Join(root, "malta", "tree") {
		t.Fatalf("malta: %+v", ws)
	}
	if deploy := d.Find("malta/deploy"); deploy == nil || deploy.Dir != project(root, "malta", "deploy") || deploy.Depth() != 1 {
		t.Fatalf("malta/deploy: %+v", deploy)
	}

	// A shallow workspace lists its projects and no folder inside them.
	shallow := &Discovery{Root: root, Discover: true, Workspaces: []Config{{ID: "malta", Shallow: true}}}
	ids = ids[:0]
	for _, f := range shallow.List() {
		ids = append(ids, f.ID)
	}
	if want := []string{"agent-data", "infra", "malta", "malta/agent-data", "malta/deploy"}; !slices.Equal(ids, want) {
		t.Fatalf("shallow: got %v, want %v", ids, want)
	}

	// Every lists a context only when it has a job, as any folder.
	every := &Discovery{Root: root, Discover: true, Workspaces: []Config{{ID: "malta"}}, Every: true}
	ids = ids[:0]
	for _, f := range every.List() {
		ids = append(ids, f.ID)
	}
	if want := []string{"infra", "malta/agent-data", "malta/deploy", "malta/deploy/web"}; !slices.Equal(ids, want) {
		t.Fatalf("every: got %v, want %v", ids, want)
	}
}

// A directory of a workspace tree named internal or _ lists nothing, nor
// do the folders inside it: the names are task-ui's own. Deeper down they
// are ordinary ones.
func TestDiscovery_SkipsInternal(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	projectFiles(root, "", "internal", map[string]string{"Taskfile.yml": "tasks:\n  x:\n    desc: X\n"})
	projectFiles(root, "", "internal-tools", map[string]string{"Taskfile.yml": "tasks:\n  y:\n    desc: Y\n"})
	projectFiles(root, "", "_", map[string]string{"Taskfile.yml": "tasks:\n  u:\n    desc: U\n"})
	projectFiles(root, "", "deploy", map[string]string{
		"internal/Taskfile.yml": "tasks:\n  z:\n    desc: Z\n",
		"_/Taskfile.yml":        "tasks:\n  v:\n    desc: V\n",
	})

	d := &Discovery{Root: root, Discover: true}
	ids := []string{}
	for _, f := range d.List() {
		ids = append(ids, f.ID)
	}
	if want := []string{"deploy", "deploy/_", "deploy/internal", "internal-tools"}; !slices.Equal(ids, want) {
		t.Fatalf("folders: got %v, want %v", ids, want)
	}
}

// Ignored names what a checkout ignores, asked of a directory with a
// .git alone: an ignored build copy below a checkout stays out.
func TestDiscovery_Ignored(t *testing.T) {
	root := t.TempDir()
	checkout := project(root, "", "app")
	write(t, filepath.Join(checkout, ".git", "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(checkout, "Taskfile.yml"), "tasks:\n  build:\n    desc: Build\n")
	write(t, filepath.Join(checkout, "dist", "Taskfile.yml"), "tasks:\n  copy:\n    desc: Copy\n")
	write(t, filepath.Join(checkout, "tools", "Taskfile.yml"), "tasks:\n  lint:\n    desc: Lint\n")

	var asked []string
	d := &Discovery{Root: root, Discover: true, Ignored: func(dir string) []string {
		asked = append(asked, dir)
		return []string{"dist"}
	}}
	ids := []string{}
	for _, f := range d.List() {
		ids = append(ids, f.ID)
	}
	slices.Sort(ids)
	if want := []string{"app", "app/tools"}; !slices.Equal(ids, want) {
		t.Fatalf("folders: got %v, want %v", ids, want)
	}
	if want := []string{checkout}; !slices.Equal(asked, want) {
		t.Fatalf("asked: got %v, want %v", asked, want)
	}
}

func folderIDs(list []*Folder) []string {
	result := []string{}
	for _, f := range list {
		result = append(result, f.ID)
	}
	slices.Sort(result)
	return result
}

// everyTree is a root with a workspace whose project ignores a deep
// checkout with jobs, a shallow project with a nested folder and a
// folder with nothing to run.
func everyTree(t *testing.T) (string, func(string) []string) {
	t.Helper()
	root := t.TempDir()
	const task = "tasks:\n  build:\n    desc: Build\n"
	checkout := project(root, "ws", "tooling")
	write(t, filepath.Join(checkout, ".git", "HEAD"), "ref: main\n")
	write(t, filepath.Join(checkout, "Taskfile.yml"), task)
	write(t, filepath.Join(checkout, "lib", "app", "Taskfile.yml"), task)
	write(t, filepath.Join(checkout, "docs", "README.md"), "nothing to run")
	projectFiles(root, "", "proj", map[string]string{
		"Taskfile.yml":          task,
		"sub/deep/Taskfile.yml": task,
	})
	ignored := func(dir string) []string {
		if dir == checkout {
			return []string{"lib/app"}
		}
		return nil
	}
	return root, ignored
}

func TestDiscoveryEvery(t *testing.T) {
	t.Parallel()
	root, ignored := everyTree(t)
	config := []Config{{ID: "proj", Shallow: true, Allow: []string{"ops"}}}
	workspaces := []Config{{ID: "ws"}}

	sidebar := &Discovery{Root: root, Discover: true, Config: config, Workspaces: workspaces, Ignored: ignored}
	if got, want := folderIDs(sidebar.List()), []string{"proj", "ws", "ws/tooling"}; !slices.Equal(got, want) {
		t.Fatalf("settings listing: got %v, want %v", got, want)
	}

	every := &Discovery{Root: root, Discover: true, Config: config, Workspaces: workspaces, Ignored: ignored, Every: true}
	if got, want := folderIDs(every.List()), []string{"proj", "proj/sub/deep", "ws/tooling", "ws/tooling/lib/app"}; !slices.Equal(got, want) {
		t.Fatalf("every listing: got %v, want %v", got, want)
	}
	app := every.Find("ws/tooling/lib/app")
	if app == nil || app.Job("build") == nil {
		t.Fatalf("ignored checkout's jobs: %+v", app)
	}
	if proj := every.Find("proj"); proj == nil || !slices.Equal(proj.Allow, []string{"ops"}) {
		t.Fatalf("project configuration not applied: %+v", proj)
	}
	if every.Find("ws/tooling/docs") != nil {
		t.Fatal("a folder without jobs lists")
	}
}
