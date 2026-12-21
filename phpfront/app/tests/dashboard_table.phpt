name: Dashboard table
description: >
  One row per agent sorted by the day's acts, with the week, the success rate
  and the palette colour; the Excel view carries the same agents by day.
---
<?php

require "ext/autoload.php";

require "modules/dashboard/mod_dashboard.php";

$mod = new mod_dashboard;
$db = Task\DB::reader();
$stats = new Task\Dashboard\Stats($db, "fx-dash-none");
$calendar = $stats->calendar(mod_dashboard::DAYS());
$today = $calendar[count($calendar) - 1];
$week = $stats->shift($today, -6);
$day = $today;

$rows = [
	["day" => $today, "folder" => "fx-dash-ws/a", "job" => "build", "user_id" => "u1", "user_name" => "ann", "runs" => 2, "failed" => 1, "last_seen" => "2026-12-05 10:00:00"],
	["day" => $calendar[count($calendar) - 3], "folder" => "fx-dash-ws/a", "job" => "test", "user_id" => "u2", "user_name" => "bob", "runs" => 5, "failed" => 0, "last_seen" => "2026-12-05 09:00:00"],
];
$chrome = new Task\Chrome($db);
$agents = $mod->agents($chrome, $rows, $day, $week, ["rows" => []], $stats);

// The busiest day first, then the busier week, then the name.
foreach ($agents as $agent) {
	echo $agent["name"], " ", $agent["day_runs"], "/", $agent["day_failed"], " ", $agent["week_runs"], "/", $agent["week_failed"], " ", $agent["success"], " ", $agent["color"] === Task\AgentColor::of($agent["name"]) ? "color" : "bad", "\n";
}

$days = $mod->chart($calendar, $rows, $day, "table", "fx-dash-ws");
$table = $mod->table($agents, $days, $rows, "table", "fx-dash-ws", $day);

echo $table["mode"], " ", count($table["rows"]), " ", $table["empty"] ? "empty" : "rows", " ", strpos($table["plain_hx"], "day=" . $day) !== false ? "plain" : "bad", "\n";

// The Excel view is the same agents across the chart's fourteen days.
$excel = $mod->table($agents, $days, $rows, "excel", "fx-dash-ws", $day);
$book = $excel["excel"];

echo $excel["mode"], " ", count($book["rows"]), " ", count($book["rows"][0]["cells"]), "\n";
echo $book["rows"][0]["name"], " ", $book["rows"][0]["cells"][13]["runs"], "/", $book["rows"][0]["cells"][13]["level"], "\n";
echo $book["rows"][1]["name"], " ", $book["rows"][1]["cells"][11]["runs"], "/", $book["rows"][1]["cells"][11]["level"], "\n";
echo $book["totals"][11]["count"], " ", $book["totals"][13]["count"], " ", $book["rows"][1]["total"], "\n";

$none = $mod->table([], $mod->chart($calendar, [], $day, "table", "fx-dash-ws"), [], "table", "fx-dash-ws", $day);

echo $none["empty"] ? "empty" : "bad", "\n";
---
ann 2/1 2/1 50% color
bob 0/0 5/0 100% color
table 2 rows plain
excel 2 14
ann 2/2
bob 5/4
5 2 5
empty
