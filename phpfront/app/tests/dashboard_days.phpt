name: Dashboard days
description: >
  The chart is the last fourteen days, oldest first, each bar a link to the
  day it counts; a day outside the window is today, and the view toggle keeps
  its query in the link.
---
<?php

require "ext/autoload.php";

require "modules/dashboard/mod_dashboard.php";

$mod = new mod_dashboard;
$stats = new Task\Dashboard\Stats(null, "fx-dash-none");
$calendar = $stats->calendar(mod_dashboard::DAYS());

echo count($calendar), " ", $calendar[0] < $calendar[1] ? "asc" : "desc", "\n";

$today = $calendar[count($calendar) - 1];
$last = count($calendar) - 1;

// Two users: three acts with one failure today, two acts three days back.
$rows = [
	["day" => $today, "folder" => "fx-dash-ws/a", "job" => "build", "user_id" => "u1", "user_name" => "ann", "runs" => 3, "failed" => 1, "last_seen" => "2026-12-05 10:00:00"],
	["day" => $calendar[$last - 3], "folder" => "fx-dash-ws/a", "job" => "test", "user_id" => "u2", "user_name" => "bob", "runs" => 2, "failed" => 0, "last_seen" => "2026-12-05 09:00:00"],
];
$chart = $mod->chart($calendar, $rows, $today, "table", "fx-dash-ws");

echo $chart["total"], "/", $chart["failed"], " ", count($chart["bars"]), "\n";
echo $chart["bars"][$last]["runs"], "/", $chart["bars"][$last]["failed"], " ", $chart["bars"][$last]["active"] ? "active" : "-", "\n";
echo strpos($chart["bars"][$last]["hx"], "day=" . $today) !== false ? "day-link" : "bad", "\n";
echo preg_match('/^[A-Z][a-z]{2} \d{1,2} [A-Z][a-z]{2}$/', $chart["label"]) === 1 ? "label" : "bad", " ", strlen($chart["bars"][0]["label"]), "\n";
echo $chart["bars"][$last - 1]["active"] ? "wrong" : "single", " ", $chart["bars"][$last - 3]["runs"], "\n";

// A day outside the window and a malformed one both read as today.
echo mod_dashboard::pick("2000-01-01", $calendar, $today) === $today ? "fallback" : "bad", " ";
echo mod_dashboard::pick("nope", $calendar, $today) === $today ? "fallback" : "bad", "\n";

// The Excel view keeps its toggle in every bar's link.
$excel = $mod->chart($calendar, [], $today, "excel", "fx-dash-ws");

echo strpos($excel["bars"][$last]["hx"], "view=excel") !== false ? "excel-link" : "bad", " ", $excel["total"], "\n";

// The window is filtered by the workspace's row ID, not by its folder.
$db = Task\DB::reader();
$byId = new Task\Dashboard\Stats($db, "scope-ws-a");
$byFolder = new Task\Dashboard\Stats($db, "fx-scope-a");

echo count($byId->daily(14)), " ", count($byFolder->daily(14)), "\n";
---
14 asc
5/1 14
3/1 active
day-link
label 3
single 2
fallback fallback
excel-link 0
1 0
