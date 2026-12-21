name: Dashboard work
description: >
  The dashboard counts the day and the week per workspace and per user, and
  lists the latest runs of each with the place drawn relative to the workspace.
---
<?php

require "ext/autoload.php";

require "modules/dashboard/mod_dashboard.php";

$mod = new mod_dashboard;

// The two runs whose job a row links, which the host resolves by folder and
// job, as a catalogue would.
Task\Fixture::resolves("fx-dash", "", Task\Fixture::job("build"));
Task\Fixture::resolves("atlas/src/app", "", Task\Fixture::job("test"));

// at is a moment the rows record, in the shape a write leaves.
function at($time) {
	return "2026-11-02 " . $time . " +0000 UTC";
}

// run makes a run row for the table.
function run($id, $folder, $job, $state, $from = "", $to = "") {
	return new Task\Model\Run([
		"id" => $id,
		"folder" => $folder,
		"dir" => "",
		"job" => $job,
		"args" => "[]",
		"user_name" => "fx-dash-ann",
		"state" => $state,
		"title" => "",
		"started_at" => $from === "" ? "" : $from,
		"finished_at" => $to === "" ? "" : $to,
	]);
}

// notes is the thread each run answers, as the store's byRun reads it.
class DashNotes {
	var $threads = [];

	function byRun($id) {
		return isset($this->threads[$id]) ? $this->threads[$id] : null;
	}
}

$threads = new DashNotes;
$threads->threads["fx-dash-prompt-1"] = new Task\Threads\Note(["id" => "fx-dash-note-1", "body" => "why is the build red", "parent_id" => ""]);
$access = new Task\Access(null);
$who = new Task\Who($access, ["fx-dash-ann" => "runner"]);

// line is a row as the table reads it.
function line($row) {
	return implode("|", [$row["task"], $row["href"], $row["place"], $row["took"], $row["who"]["user"]["name"]]);
}

// A job's row opens the page of the job and reads its place as the folder.
$job = $mod->work(run("fx-dash-job-1", "fx-dash", "build", "running", at("10:01:00.000"), at("10:01:02.500")), $who, $threads, true, [], "internal");
echo line($job), "\n";

// A run of a named workspace drops the workspace from its place.
$app = $mod->work(run("fx-dash-app-1", "atlas/src/app", "test", "ok", at("10:02:00.000"), at("10:02:01.000")), $who, $threads, true, ["atlas"], "atlas");
echo line($app), "\n";

// A prompt's row opens its thread, and one the reader may not read opens none.
$prompt = run("fx-dash-prompt-1", "internal", "@claude-prompt", "running", at("10:03:00.000"), at("10:03:00.000"));
echo line($mod->work($prompt, $who, $threads, true, [], "internal")), "\n";
echo line($mod->work($prompt, $who, $threads, false, [], "internal")), "\n";

// A command on a host opens the host's page.
$host = $mod->work(run("fx-dash-host-1", "internal", "@host:db1", "running", at("10:04:00.000"), at("10:04:00.000")), $who, $threads, true, [], "internal");
echo line($host), "\n";

// The counts are a sum per folder, job and user, over the last seven days.
$stats = new Task\Dashboard\Stats;
$found = array_values(array_filter($stats->totals(), function($row) {
	return strpos(Task\Row::text($row, "user_name"), "fx-dash-") === 0;
}));
usort($found, function($one, $other) {
	$left = Task\Row::text($one, "folder") . "/" . Task\Row::text($one, "job");
	$right = Task\Row::text($other, "folder") . "/" . Task\Row::text($other, "job");

	return strcmp($left, $right);
});

foreach ($found as $row) {
	echo $row["folder"], "/", $row["job"], " ", $row["day_runs"], "/", $row["day_failed"], " ", $row["week_runs"], "/", $row["week_failed"], "\n";
}

// A workspace and a user are the sum of their rows, and the badge names both windows.
$sums = $mod->totals($found, ["atlas"]);
$space = $sums["spaces"]["internal"];
$badge = mod_dashboard::badge($space);
echo "space ", $space["day_runs"], "/", $space["day_failed"], " ", $space["week_runs"], "/", $space["week_failed"], " ", $badge["title"], "\n";
$user = $sums["users"]["fx-dash-bob"];
echo "user ", $user["day_runs"], "/", $user["day_failed"], " ", $user["week_runs"], "/", $user["week_failed"], "\n";

// A live Claude session is drawn with its PID, its memory and its state, and
// a session of somebody else is not drawn for a reader who is not an admin.
Task\Host::$processes = [
	[
		"thread_id" => "fx-dash-t1", "question" => "why is the build red", "pid" => 4242,
		"rss" => 2 * 1024 * 1024 * 1024, "active" => false, "user_id" => "", "user_name" => "fx-dash-ann",
		"folder" => "internal", "dir" => "", "session" => "s1", "idle" => "2026-12-03T10:00:00Z",
	],
	[
		"thread_id" => "fx-dash-t2", "question" => "not mine", "pid" => 1,
		"rss" => 0, "active" => true, "user_id" => "fx-dash-other", "user_name" => "other",
		"folder" => "", "dir" => "", "session" => "s2", "idle" => "2026-12-03T10:00:00Z",
	],
];
// A run the runner lists but the table does not hold is no row of the list.
Task\Host::$running = [["key" => "fx-dash-gone", "id" => "fx-dash-gone", "state" => "running"]];

$chrome = new Task\Chrome;
$live = $mod->processes($chrome);
echo $live["count"], " ", $live["rows"][0]["pid"], " ", $live["rows"][0]["state"], " ", $live["rows"][0]["memory"], " ", $live["rows"][0]["href"], "\n";
Task\Host::$processes = [];
Task\Host::$running = [];

// A session the host gave no idle moment for has been idle for no time it names.
echo mod_dashboard::idleAgo(""), " ", mod_dashboard::idleAgo("nope"), "\n";
---
build|/f/fx-dash/build|fx-dash|2.5s|fx-dash-ann
test|/f/atlas/src/app/test|src/app|1.0s|fx-dash-ann
@fx-dash-ann|/threads/fx-dash-note-1||0.0s|fx-dash-ann
@fx-dash-ann|||0.0s|fx-dash-ann
@host:db1|/inventory/hosts/db1||0.0s|fx-dash-ann
atlas/src/app/test 0/0 1/0
internal/build 2/1 2/1
space 2/1 2/1 Last 24 hours: 2 runs, 1 failed. Last 7 days: 2 runs, 1 failed.
user 0/0 1/0
1 4242 idle 2.0 GB /threads/fx-dash-t1
- -
