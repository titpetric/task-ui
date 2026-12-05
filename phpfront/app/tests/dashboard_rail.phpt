name: Dashboard rail
description: >
  The rail is the agents of the window as chips: each opens the agent's panel,
  the selected one is marked, and a name with no user row links nowhere.
---
<?php

require "ext/autoload.php";

require "modules/dashboard/mod_dashboard.php";

$mod = new mod_dashboard;
$agents = [
	[
		"id" => "u1",
		"name" => "ann",
		"who" => ["name" => "ann", "href" => "", "initials" => "an", "role" => "runner"],
		"color" => Task\AgentColor::of("ann"),
		"day_runs" => 3,
		"running" => 1,
	],
	[
		"id" => "",
		"name" => "ghost",
		"who" => ["name" => "ghost", "href" => "", "initials" => "gh", "role" => ""],
		"color" => Task\AgentColor::of("ghost"),
		"day_runs" => 0,
		"running" => 0,
	],
	[
		"id" => "u2",
		"name" => "bob",
		"who" => ["name" => "bob", "href" => "", "initials" => "bo", "role" => "runner"],
		"color" => Task\AgentColor::of("bob"),
		"day_runs" => 1,
		"running" => 0,
	],
];
$rail = $mod->rail($agents, "2026-12-05", "table", "fx-dash-ws", "u1");

echo count($rail["rows"]), " ", $rail["empty"] ? "empty" : "rows", "\n";
echo $rail["rows"][0]["selected"] ? "selected" : "-", " ", $rail["rows"][1]["selected"] ? "selected" : "-", "\n";
echo $rail["rows"][0]["href"], "\n";
echo $rail["rows"][0]["hx"], "\n";
echo $rail["rows"][1]["hx"] === "" ? "no-link" : "bad", " ", $rail["rows"][1]["href"], "\n";
echo $rail["rows"][0]["running"], " ", $rail["rows"][2]["running"], "\n";

// The Excel view keeps its toggle in the panel's link.
$excel = $mod->rail($agents, "2026-12-05", "excel", "fx-dash-ws", "");

echo strpos($excel["rows"][0]["hx"], "view=excel") !== false ? "excel" : "bad", " ", $excel["rows"][0]["selected"] ? "selected" : "-", "\n";

// An agent is drawn in a stable colour, and an empty list says so.
echo Task\AgentColor::of("ann") === Task\AgentColor::of("ann") ? "stable" : "drift", " ", strlen(Task\AgentColor::of("ann")), "\n";

$none = $mod->rail([], "2026-12-05", "table", "fx-dash-ws", "");

echo $none["empty"] ? "empty" : "bad", "\n";
---
3 rows
selected -
/w/fx-dash-ws/dashboard?day=2026-12-05&user=u1
/w/fx-dash-ws/dashboard/user/u1?day=2026-12-05
no-link /w/fx-dash-ws/dashboard?day=2026-12-05
1 0
excel -
stable 7
empty
