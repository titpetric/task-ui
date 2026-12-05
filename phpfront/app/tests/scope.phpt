name: scope
description: A storage reads the rows of the workspace the page names, and none of another.
---
<?php

require "ext/autoload.php";

// Two workspaces of its own, seeded in setup.php, so a foreign row of the
// suite's database is no row of either.
Task\Route::workspace("fx-scope-a");
Task\Scope::forget();

$workflows = new Task\Workflows\Workflows;
$schedules = new Task\Schedules\Schedules;
$artifacts = new Task\Artifacts\Artifacts;
$runs = new Task\Runs\Runs;

$names = [];

foreach ($workflows->all() as $workflow) {
	$names[] = $workflow->getName();
}

sort($names);
echo implode(",", $names), "\n";

echo count($workflows->allSteps()), "\n";

$out = [];

foreach ($schedules->all() as $schedule) {
	$out[] = $schedule->getId();
}

sort($out);
echo implode(",", $out), "\n";

$out = [];

foreach ($artifacts->find() as $artifact) {
	$out[] = $artifact->getName();
}

sort($out);
echo implode(",", $out), "\n";

$out = [];

foreach ($runs->find() as $run) {
	$out[] = $run->getId();
}

sort($out);
echo implode(",", $out), "\n";
---
a-flow
0
scope-sched-a
a.txt
scope-run-a,scope-run-today
