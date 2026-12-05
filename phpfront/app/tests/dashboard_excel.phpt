name: Dashboard Excel view
description: >
  The Excel view is one row per agent and one column per day: acts summed per
  cell, a shade by the busiest cell, totals per day and per agent, and no row
  outside the chart's window.
---
<?php

require "ext/autoload.php";

require "modules/dashboard/mod_dashboard.php";

$mod = new mod_dashboard;
$days = ["bars" => []];

for ($i = 0; $i < 14; $i++) {
	$day = "2026-12-" . sprintf("%02d", $i + 1);
	$days["bars"][] = ["day" => $day, "stamp" => $day, "label" => "D" . $i, "title" => ""];
}

$agents = [
	["name" => "ann", "who" => ["href" => ""], "color" => "#7aa2f7"],
	["name" => "bob", "who" => ["href" => "/users/bob"], "color" => "#9ece6a"],
];
$rows = [
	["day" => "2026-12-14", "user_name" => "ann", "runs" => 1, "failed" => 0],
	["day" => "2026-12-14", "user_name" => "ann", "runs" => 1, "failed" => 1],
	["day" => "2026-12-10", "user_name" => "bob", "runs" => 4, "failed" => 0],
	["day" => "2020-01-01", "user_name" => "ann", "runs" => 9, "failed" => 0],
];
$book = $mod->excel($agents, $days, $rows, "fx-dash-ws");

echo count($book["rows"]), " ", count($book["rows"][0]["cells"]), " ", count($book["totals"]), "\n";
echo $book["rows"][0]["name"], " ", $book["rows"][0]["cells"][13]["runs"], "/", $book["rows"][0]["cells"][13]["failed"], "/", $book["rows"][0]["cells"][13]["level"], "\n";
echo $book["rows"][1]["name"], " ", $book["rows"][1]["cells"][9]["runs"], "/", $book["rows"][1]["cells"][9]["level"], " ", $book["rows"][1]["href"], "\n";
echo $book["totals"][9]["count"], " ", $book["totals"][13]["count"], "\n";

// The day outside the window is not counted anywhere, in a cell or in a total.
echo $book["rows"][0]["total"], "/", $book["rows"][0]["failed"], " ", $book["rows"][1]["total"], "\n";

// A name no agent holds has no row of its own.
$only = $mod->excel([$agents[0]], $days, $rows, "fx-dash-ws");

echo count($only["rows"]), " ", $only["rows"][0]["name"], "\n";
---
2 14 14
ann 2/1/2
bob 4/4 /users/bob
4 2
2/1 4
1 ann
