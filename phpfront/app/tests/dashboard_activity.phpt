name: Dashboard activity
description: >
  The workspace dashboard groups its runs by job with each job's failures, and
  the process list adds a killed thread with the reply a restart rolls back to.
---
<?php

require "ext/autoload.php";

require "modules/dashboard/mod_dashboard.php";

Task\Host::$whoami = "fx-kill-ann";
Task\Host::$folders = [
	Task\Fixture::folder("fx-kill-ws"),
	Task\Fixture::folder("fx-kill-ws/app", [Task\Fixture::job("build"), Task\Fixture::job("test")]),
];

$db = Task\DB::reader();
$chrome = new Task\Chrome($db);
$mod = new mod_dashboard;
$activity = $mod->activity($chrome, "fx-kill-ws", "2000-01-01 00:00:00");

echo $activity["total"], " ", count($activity["rows"]), " ", $activity["failed"], "\n";
echo $activity["rows"][0]["lead"], " ", $activity["rows"][0]["state"], "\n";

foreach ($activity["rows"] as $row) {
	if ($row["lead"] === "build") {
		echo $row["runs"], " ", $row["failed"], " ", $row["width"], "\n";
	}
}

$killed = $mod->killed($chrome, "fx-kill-ws");

echo count($killed), " ", $killed[0]["kind"], " ", $killed[0]["restart"], " ", $killed[0]["state"], "\n";
echo $killed[0]["title"], "\n";
echo $killed[0]["href"], "\n";
echo $killed[1]["kind"], " ", $killed[1]["state"], " ", $killed[1]["rerun"], "\n";

Task\Host::$whoami = "";
Task\Host::$folders = [];
---
4 3 2
@claude killed
2 1 100
2 thread fx-kill-2 killed
restart the deploy
/threads/fx-kill-1
failed failed fx-kill-r2
