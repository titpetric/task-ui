name: Dashboard render
description: >
  The dashboard templates render the chart, the rail, the table and the panel,
  and the page carries them inside the shell with the vendored htmx; the index
  draws its workspace list and no dashboard.
---
<?php

require "ext/autoload.php";

require "modules/dashboard/mod_dashboard.php";

$mod = new mod_dashboard;
$db = Task\DB::reader();
$stats = new Task\Dashboard\Stats($db, "fx-dash-none");
$calendar = $stats->calendar(14);
$day = $calendar[count($calendar) - 1];
$rows = [
	["day" => $day, "folder" => "fx-dash-ws/a", "job" => "build", "user_id" => "u1", "user_name" => "ann", "runs" => 2, "failed" => 1, "last_seen" => "2026-12-05 10:00:00"],
];
$chrome = new Task\Chrome($db);
$agents = $mod->agents($chrome, $rows, $day, $stats->shift($day, -6), ["rows" => []], $stats);
$days = $mod->chart($calendar, $rows, $day, "table", "fx-dash-ws");
$data = [
	"folder" => "fx-dash-ws",
	"day" => $day,
	"view" => "table",
	"status" => $mod->status($day, $agents),
	"days" => $days,
	"rail" => $mod->rail($agents, $day, "table", "fx-dash-ws", ""),
	"table" => $mod->table($agents, $days, $rows, "table", "fx-dash-ws", $day),
	"panel" => $mod->panel($chrome, "", $day, "table", "fx-dash-ws", [], $agents, $stats),
	"activity" => [
		"rows" => [[
			"lead" => "build", "trail" => "fx-dash-ws/a", "href" => "/runs/fx-dash-r1",
			"state" => "failed", "tone" => "bad", "ago" => "1h ago", "stamp" => "",
			"started" => "", "runs" => 3, "failed" => 1, "width" => 100, "bad" => 33,
			"title" => "3 acts, 1 failed",
		]],
		"total" => 3, "failed" => 1, "empty" => false,
	],
	"processes" => [
		"count" => 0, "killed" => 1,
		"rows" => [[
			"kind" => "thread", "id" => "fx-kill-run", "title" => "restart the deploy",
			"href" => "/threads/fx-kill-1", "workspace" => "fx-dash-ws", "workspaceHref" => "",
			"who" => $chrome->who()->of("ann"), "state" => "killed", "tone" => "bad",
			"pid" => "", "detail" => "1h ago", "memory" => "", "stop" => "",
			"restart" => "fx-kill-2", "rerun" => "fx-kill-run",
		]],
	],
];
$view = new Task\View($mod, $chrome);
$html = $view->partial("dashboard.tpl", $data);

echo substr_count($html, "class=\"day hit-"), " ", strpos($html, "hx-get=\"/w/fx-dash-ws/dashboard?day=") !== false ? "hx" : "bad", "\n";
echo strpos($html, "id=\"dashboard-table\"") !== false ? "table" : "bad", " ", strpos($html, "id=\"dashboard-panel\"") !== false ? "panel" : "bad", " ", strpos($html, "dash-chip") !== false ? "rail" : "bad", "\n";
echo strpos($html, "aria-live=\"polite\"") !== false ? "live" : "bad", " ", strpos($html, "ann") !== false ? "agent" : "bad", "\n";
echo strpos($html, "Project activity") !== false ? "activity" : "bad", " ", strpos($html, "dash-job-bar") !== false ? "bar" : "bad", " ", strpos($html, "data-restart=\"fx-kill-2\"") !== false ? "restart" : "bad", "\n";

// The Excel view draws the dense matrix in place of the table.
$data["table"] = $mod->table($agents, $days, $rows, "excel", "fx-dash-ws", $day);

echo strpos($view->partial("dashboard.tpl", $data), "dash-excel") !== false ? "excel" : "bad", "\n";

// The full page carries the fragment inside the shell, with htmx and the module's script.
$head = new Task\Head("Dashboard");
$book = ["head" => $head->data(), "processes" => ["rows" => [], "count" => 0], "dashboard" => $data];

ob_start();
$view->page($book);
$page = ob_get_clean();

echo strpos($page, "<div id=\"dashboard\"") !== false ? "page" : "bad", " ", strpos($page, "htmx.min.js") !== false ? "htmx" : "bad", " ", strpos($page, "modules/dashboard/dashboard.js") !== false ? "js" : "bad", "\n";

// The index draws the workspaces and no dashboard.
$index = ["head" => $head->data(), "processes" => ["rows" => [], "count" => 0], "workspaces" => [], "dashboard" => null];

ob_start();
$view->page($index);
$page = ob_get_clean();

echo strpos($page, "No workspaces yet") !== false ? "empty" : "bad", " ", strpos($page, "id=\"dashboard\"") === false ? "no-dashboard" : "leak", "\n";

// The process manager draws one row per process, the actions in the last
// column and each a .btn-xs control: a run ends by its ID, a session by its
// thread.
$procs = [
	"count" => 2,
	"rows" => [
	[
		"kind" => "run",
		"id" => "fx-proc-run-1",
		"title" => "build",
		"href" => "/runs/fx-proc-run-1",
		"workspace" => "fx-proc-ws",
		"workspaceHref" => "/w/fx-proc-ws",
		"who" => $chrome->who()->of("ann"),
		"state" => "running",
		"tone" => "signal",
		"pid" => "",
		"detail" => "1m",
		"memory" => "",
		"stop" => "fx-proc-run-1",
	],
	[
		"kind" => "claude",
		"id" => "fx-proc-thread-1",
		"title" => "why is the build red",
		"href" => "/threads/fx-proc-thread-1",
		"workspace" => "fx-proc-ws",
		"workspaceHref" => "/w/fx-proc-ws",
		"who" => $chrome->who()->of("ann"),
		"state" => "idle",
		"tone" => "",
		"pid" => "4242",
		"detail" => "2m",
		"memory" => "2.0 GB",
		"stop" => "fx-proc-thread-1",
	],
	],
];
$html = $view->partial("processes.tpl", ["data_processes" => $procs]);

echo substr_count($html, "btn btn-xs"), " ", substr_count($html, "data-stop=\"fx-proc-run-1\""), " ", substr_count($html, "data-stop-thread=\"fx-proc-thread-1\""), " ", substr_count($html, "data-kill-thread=\"fx-proc-thread-1\""), " ", strpos($html, "<th class=\"actions\">Actions</th>") !== false ? "last" : "bad", "\n";
---
14 hx
table panel rail
live agent
activity bar restart
excel
page htmx js
empty no-dashboard
6 1 1 1 last
