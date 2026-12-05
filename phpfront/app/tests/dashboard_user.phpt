name: Dashboard user panel
description: >
  The panel of one agent is their day: the counts, the success rate, and the
  acts they ran on that day; a closed panel says where to pick one and an
  unknown user says so.
---
<?php

require "ext/autoload.php";

require "modules/dashboard/mod_dashboard.php";

$mod = new mod_dashboard;
$db = Task\DB::reader();
$stats = new Task\Dashboard\Stats($db, "");
$calendar = $stats->calendar(14);
$day = $calendar[count($calendar) - 1];
Task\Host::$whoami = "fx-panel-ann";
$chrome = new Task\Chrome($db);
$agents = [[
	"name" => "fx-panel-ann",
	"color" => Task\AgentColor::of("fx-panel-ann"),
	"who" => ["name" => "fx-panel-ann", "href" => "", "initials" => "fp", "role" => "runner"],
	"day_runs" => 1,
	"day_failed" => 0,
	"week_runs" => 1,
	"success" => "100%",
	"last_ago" => "just now",
]];

$panel = $mod->panel($chrome, "fx-panel-u1", $day, "table", "fx-dash-ws", [], $agents, $stats);

echo $panel["empty"] ? "empty" : "open", " ", $panel["name"], " ", $panel["id"], "\n";
echo $panel["runs"], " ", $panel["week"], " ", $panel["success"], "\n";
echo count($panel["acts"]), " ", count($panel["acts"]) === 1 ? $panel["acts"][0]["task"] : "", " ", strlen($panel["acts"][0]["time"]), "\n";
echo strpos($panel["close_hx"], "panel=0") !== false ? "close" : "bad", " ", strpos($panel["close_href"], "day=" . $day) !== false ? "href" : "bad", "\n";
echo strpos($panel["day_label"], " ") !== false ? "day" : "bad", "\n";

// A closed panel names the pick, and an unknown user is missing.
$closed = $mod->panel($chrome, "", $day, "table", "fx-dash-ws", [], [], $stats);

echo $closed["empty"] ? "closed" : "bad", " ", $closed["missing"] ? "missing" : "hint", "\n";

$missing = $mod->panel($chrome, "nope", $day, "table", "fx-dash-ws", [], [], $stats);

echo $missing["missing"] ? "missing" : "bad", " ", $missing["empty"] ? "empty" : "bad", "\n";
---
open fx-panel-ann fx-panel-u1
1 1 100%
1 build 5
close href
day
closed hint
missing empty
