name: scope
description: A storage reads the rows of the workspace the page names, and none of another.
---
<?php

require "ext/autoload.php";

// Two workspaces of its own, so a foreign row of the suite's database is no
// row of either.
$db = Task\DB::writer();

foreach ([["scope-ws-a", "fx-scope-a"], ["scope-ws-b", "fx-scope-b"]] as $space) {
	$db->replace("workspace", ["id" => $space[0], "folder" => $space[1], "sort" => 99]);
}

$db->replace("workflow", ["id" => "scope-flow-a", "name" => "a-flow", "workspace_id" => "scope-ws-a"]);
$db->replace("workflow", ["id" => "scope-flow-b", "name" => "b-flow", "workspace_id" => "scope-ws-b"]);
$db->replace("schedule", ["id" => "scope-sched-a", "folder" => "fx-scope-a/x", "job" => "build", "expression" => "@daily", "workspace_id" => "scope-ws-a"]);
$db->replace("schedule", ["id" => "scope-sched-b", "folder" => "fx-scope-b/x", "job" => "build", "expression" => "@daily", "workspace_id" => "scope-ws-b"]);
$db->replace("artifact", ["id" => "scope-art-a", "run_id" => "", "folder" => "fx-scope-a/x", "job" => "build", "name" => "a.txt", "path" => "scope/a.txt", "workspace_id" => "scope-ws-a"]);
$db->replace("artifact", ["id" => "scope-art-b", "run_id" => "", "folder" => "fx-scope-b/x", "job" => "build", "name" => "b.txt", "path" => "scope/b.txt", "workspace_id" => "scope-ws-b"]);
$db->replace("run", ["id" => "scope-run-a", "folder" => "fx-scope-a/x", "job" => "build", "workspace_id" => "scope-ws-a"]);
$db->replace("run", ["id" => "scope-run-b", "folder" => "fx-scope-b/x", "job" => "build", "workspace_id" => "scope-ws-b"]);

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
scope-run-a
