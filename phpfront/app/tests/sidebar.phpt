name: sidebar
description: Task\Sidebar is the top block of the sidebar as one reader sees it - the modules that enabled a row, in the table's order, less what is hidden and what their rules deny, each row named by its own modinfo.php.
---
<?php

// The menu is the module list, so the fixture writes the modules and the
// table holds only their order and visibility. A row's title and icon are the
// module's own: the saved row spells both differently, and neither is read.

$db = Task\DB::writer();

$db->replace("sidebar", ["id" => "fx-sb-1", "kind" => "view", "href" => "/fx-sb/runs", "title" => "Stale", "icon" => "box", "position" => 3, "rule" => "run"]);
$db->replace("sidebar", ["id" => "fx-sb-2", "kind" => "view", "href" => "/fx-sb/notes", "title" => "Notes", "icon" => "note", "position" => 2, "rule" => "note/view"]);
$db->replace("sidebar", ["id" => "fx-sb-3", "kind" => "view", "href" => "/fx-sb/open", "title" => "Open", "icon" => "", "position" => 1, "rule" => ""]);
$db->replace("sidebar", ["id" => "fx-sb-4", "kind" => "view", "href" => "/fx-sb/off", "title" => "Hidden", "icon" => "box", "position" => 0, "hidden" => 1, "rule" => ""]);
$db->replace("sidebar", ["id" => "fx-sb-5", "kind" => "view", "href" => "/fx-sb/settings", "title" => "Settings", "icon" => "cog", "position" => 4, "rule" => "settings"]);
$db->replace("sidebar", ["id" => "fx-sb-6", "kind" => "module", "href" => "/m/titpetric/fx-sb", "title" => "A module", "icon" => "flow", "position" => 5, "rule" => ""]);

function mod($name, $title, $icon, $href, $sidebar, $rule) {
	$module = new Task\Module;
	$module->setName($name);
	$module->setTitle($title);
	$module->setIcon($icon);
	$module->setSideBarHref($href);
	$module->setSideBarRule($rule);

	if ($sidebar) {
		$module->enableSideBar();
	}

	return $module;
}

$modules = [
	mod("taskui/runs", "Runs", "play", "/fx-sb/runs", true, "run"),
	mod("taskui/notes", "Notes", "note", "/fx-sb/notes", true, "note/view"),
	mod("taskui/open", "Open", "", "/fx-sb/open", true, ""),
	mod("taskui/off", "Hidden", "box", "/fx-sb/off", true, ""),
	mod("taskui/settings", "Settings", "settings", "/fx-sb/settings", true, "settings"),
	mod("taskui/module", "A module", "flow", "/m/titpetric/fx-sb", true, ""),
	mod("taskui/new", "New", "grid", "/fx-sb/new", true, ""),
	mod("taskui/quiet", "Quiet", "box", "/fx-sb/quiet", false, ""),
];


Task\Host::$rules = [
	"paths" => ["note/view", "run", "user/view"],
	"checks" => ["note/view", "run", "user/view"],
	"extras" => [],
];
Task\Host::$base = "/development";

$sidebar = new Task\Sidebar(null, $modules);

// mine is the rows this fixture's modules answer, each as its title and the
// link the component draws.
function mine($items) {
	$out = [];

	foreach ($items as $item) {
		if (strpos($item["href"], "/development/fx-sb/") === 0 || strpos($item["href"], "/m/titpetric/fx-sb") === 0) {
			$out[] = $item["title"] . "=" . $item["href"];
		}
	}

	return $out;
}

// The reader runs jobs and reads nobody's settings, so the rows they may see
// are the open one, Runs and the module. The hidden row is nobody's, and a
// module that never enabled a row is never listed.
$runner = new Task\Model\User(["id" => "fx-sb-u1", "name" => "fx-sb-ann", "role" => "runner"]);
$role = new Task\Policy(["run" => Task\Policy::ALLOW()]);
$access = new Task\Access($runner, $role);
$items = $sidebar->items($access, "/fx-sb/runs");

echo implode(",", mine($items)), "\n";

// A reader who may read a section of the settings sees the settings row,
// which is the one rule that is not a permission path.
$reads = new Task\Policy(["run" => Task\Policy::ALLOW(), "user/view" => Task\Policy::ALLOW()]);
$keeper = new Task\Access($runner, $reads);

echo implode(",", mine($sidebar->items($keeper, "/fx-sb/runs"))), "\n";

// A reader with no policy at all sees the rows that carry no rule.
$bare = new Task\Policy();
$nobody = new Task\Access($runner, $bare);

echo implode(",", mine($sidebar->items($nobody, "/fx-sb/runs"))), "\n";

// The link is the whole one: this application's rows carry the prefix, and a
// module's row does not, because a module is another application on the
// instance and sits outside this one's mount.
$links = [];

foreach ($items as $item) {
	$links[$item["title"]] = $item["href"];
}

echo $links["Runs"], " ", $links["A module"], "\n";

// The settings table is every enabled module, hidden ones too, in the table's
// order: the one no row saved goes last. Each carries the module's own title,
// icon and description, not the saved row's.
foreach ($sidebar->rows($sidebar->all()) as $row) {
	echo $row["title"], "=", $row["hidden"] ? "hidden" : "shown", "=", $row["kind"], "=", $row["icon"], "\n";
}

// The page being read is the row it sits under: the row's own path, and
// anything below it. The dashboard is its own path alone, so a page does not
// light every row.
echo var_export(Task\Sidebar::active("/fx-sb/runs", "/fx-sb/runs"), true), " ", var_export(Task\Sidebar::active("/fx-sb/runs", "/fx-sb/runs/01hz"), true), "\n";
echo var_export(Task\Sidebar::active("/fx-sb/runs", "/fx-sb/runsaway"), true), " ", var_export(Task\Sidebar::active("/", "/fx-sb/runs"), true), " ", var_export(Task\Sidebar::active("/", "/"), true), "\n";

// An icon from the database reaches the markup as a sprite name and nothing
// else: what is not a sprite name's character is dropped, so a value that
// tries to close the attribute arrives as a name that names no symbol, and a
// name with nothing left falls back to the one every list uses.
echo Task\Sidebar::icon("Play"), " ", Task\Sidebar::icon("note-o"), " ", Task\Sidebar::icon('"/><script>'), " ", Task\Sidebar::icon(""), "\n";

// One row by its link, and nothing for a link that names none.
$row = $sidebar->byHref("/m/titpetric/fx-sb");

echo $row->getKind(), " ", $row->getTitle(), " ", var_export($sidebar->byHref("/fx-sb/nope"), true), "\n";

// The real module tree answers the list the page draws: every module, and
// the ones whose modinfo.php enabled a row among them.
$real = task_modules();
$shown = 0;

foreach ($real as $module) {
	if ($module->getSidebar()) {
		$shown++;
	}
}

echo count($real), " ", $shown, " ", $real[0]->getSideBarHref(), "\n";

// The instance settings row is the index's alone: a workspace page carries
// the settings of its workspace, and the index keeps the instance's own.
$instance = new Task\Sidebar(null, [mod("taskui/settings", "Settings", "settings", "/settings", true, "settings")], "", "fx-sb-ws");
$links = [];

foreach ($instance->items($keeper, "/w/fx-sb-ws/workflows") as $item) {
	$links[$item["title"]] = $item["href"];
}

echo $links["Settings"], "\n";

foreach ($instance->items($keeper, "/") as $item) {
	$links[$item["title"]] = $item["href"];
}

echo $links["Settings"], "\n";

// Observability is the workspace's too: the inventory row is listed on a
// workspace page as on the index.
$observability = new Task\Sidebar(null, [mod("taskui/inventory", "Inventory", "server", "/inventory", true, "")], "", "fx-sb-ws");

echo count($observability->items($keeper, "/w/fx-sb-ws/workflows")), " ", count($observability->items($keeper, "/")), "\n";

// The index carries no workspace's own list, and a workspace page carries all
// five: Workflows, Threads, Artifacts, Scheduled and Ask.
$views = [
	mod("taskui/workflows", "Workflows", "workflow", "/workflows", true, ""),
	mod("taskui/threads", "Threads", "note", "/threads", true, ""),
	mod("taskui/artifacts", "Artifacts", "box", "/artifacts", true, ""),
	mod("taskui/schedules", "Scheduled", "clock", "/schedules", true, ""),
	mod("taskui/ask", "Ask", "magnifier", "/ask", true, ""),
];
$index = new Task\Sidebar(null, $views, "", "");
$scoped = new Task\Sidebar(null, $views, "", "fx-sb-ws");

// A page in no workspace carries none of its pages, the index and a root link alike.
echo count($index->items($keeper, "/")), " ", count($index->items($keeper, "/runs")), " ", count($scoped->items($keeper, "/w/fx-sb-ws")), "\n";

// A workspace page links each of the four under its own prefix.
Task\Route::workspace("fx-sb-ws");

$links = [];

foreach ($scoped->items($keeper, "/w/fx-sb-ws/workflows") as $item) {
	$links[$item["title"]] = $item["href"];
}

echo $links["Workflows"], " ", $links["Threads"], " ", $links["Artifacts"], " ", $links["Scheduled"], " ", $links["Ask"], "\n";

// Projects sits after Dashboard and links the selected workspace's folder page.
$top = [
	mod("taskui/dashboard", "Dashboard", "grid", "/", true, ""),
	mod("taskui/folders", "Projects", "folder", "/f", true, ""),
	mod("taskui/runs", "Runs", "play", "/runs", true, ""),
];
$nav = new Task\Sidebar(null, $top, "", "fx-sb-ws");
$order = [];
$projectHref = "";

foreach ($nav->items($keeper, "/w/fx-sb-ws") as $item) {
	$order[] = $item["title"];

	if ($item["title"] === "Projects") {
		$projectHref = $item["href"];
	}
}

echo implode(",", $order), " ", $projectHref, "\n";
---
Open=/development/fx-sb/open,Runs=/development/fx-sb/runs,A module=/m/titpetric/fx-sb,New=/development/fx-sb/new
Open=/development/fx-sb/open,Runs=/development/fx-sb/runs,Settings=/development/fx-sb/settings,A module=/m/titpetric/fx-sb,New=/development/fx-sb/new
Open=/development/fx-sb/open,A module=/m/titpetric/fx-sb,New=/development/fx-sb/new
/development/fx-sb/runs /m/titpetric/fx-sb
Hidden=hidden=view=box
Open=shown=view=box
Notes=shown=view=note
Runs=shown=view=play
Settings=shown=view=settings
A module=shown=module=flow
New=shown=view=grid
true true
false false true
play note-o script box
module A module NULL
13 10 /artifacts
/development/w/fx-sb-ws/settings
/development/settings
1 1
0 0 5
/development/w/fx-sb-ws/workflows /development/w/fx-sb-ws/threads /development/w/fx-sb-ws/artifacts /development/w/fx-sb-ws/schedules /development/w/fx-sb-ws/ask
Dashboard,Projects,Runs /development/f/fx-sb-ws
