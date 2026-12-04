name: run-work
description: The page of a Claude run tails what the run did, oldest first, says a live run waits for its first event, and answers null for a run that is not Claude's.
---
<?php

require "modules/runs/mod_run.php";

$db = Task\DB::writer();
$db->query("DELETE FROM comment WHERE id LIKE 'fx-rw-%' OR thread_id LIKE 'fx-rw-%'");
$db->query("DELETE FROM thread WHERE id LIKE 'fx-rw-%'");
$db->query("DELETE FROM comment_event WHERE comment_id LIKE 'fx-rw-%'");
$db->query("DELETE FROM run WHERE id LIKE 'fx-rw-%'");
$db->query("DELETE FROM user WHERE id LIKE 'fx-rw-%'");
$db->replace("user", ["id" => "fx-rw-u1", "name" => "fx-rw-ann", "role" => "admin", "admin" => 1]);
seed_note($db,[
	"id" => "fx-rw-n1",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-rw-u1",
	"user_name" => "fx-rw-ann",
	"body" => "why did the build fail",
	"mentions" => "",
	"state" => "working",
	"run_id" => "fx-rw-run",
	"workspace_id" => "fx-rw",
	"dir" => "fx-rw/app",
	"created_at" => "2026-11-16 10:00:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:00:00.000 +0000 UTC",
]);
seed_event($db,[
	"id" => "fx-rw-e1", "note_id" => "fx-rw-n1", "run_id" => "fx-rw-run",
	"question_id" => "fx-rw-n1", "seq" => 1, "kind" => "text",
	"tool_id" => "", "body" => "**on it**", "data" => "{}",
]);
seed_event($db,[
	"id" => "fx-rw-e2", "note_id" => "fx-rw-n1", "run_id" => "fx-rw-run",
	"question_id" => "fx-rw-n1", "seq" => 2, "kind" => "tool_use",
	"tool_id" => "t1", "body" => "", "data" => "{\"name\":\"Bash\",\"input\":{\"command\":\"go test ./...\"}}",
]);
seed_event($db,[
	"id" => "fx-rw-e3", "note_id" => "fx-rw-n1", "run_id" => "fx-rw-run",
	"question_id" => "fx-rw-n1", "seq" => 3, "kind" => "tool_result",
	"tool_id" => "t1", "body" => "ok", "data" => "{\"is_error\":false}",
]);

$rows = [
	["id" => "fx-rw-run", "job" => "@claude-prompt", "state" => "ok", "finished" => "2026-11-16 10:05:00.000 +0000 UTC"],
	["id" => "fx-rw-live", "job" => "@claude-prompt", "state" => "running", "finished" => null],
	["id" => "fx-rw-plain", "job" => "build", "state" => "ok", "finished" => "2026-11-16 10:06:00.000 +0000 UTC"],
];

foreach ($rows as $row) {
	$db->replace("run", [
		"id" => $row["id"],
		"folder" => "fx-rw",
		"job" => $row["job"],
		"dir" => "",
		"args" => "[]",
		"user_name" => "fx-rw-ann",
		"state" => $row["state"],
		"exit_code" => 0,
		"forced" => 0,
		"scheduled" => 0,
		"term_cols" => 120,
		"term_rows" => 40,
		"cast_path" => "",
		"reason" => "",
		"message" => "",
		"batch_id" => "",
		"parent_id" => "",
		"parent_kind" => "",
		"started_at" => "2026-11-16 10:00:00.000 +0000 UTC",
		"finished_at" => $row["finished"],
	]);
}

$runs = new Task\Runs\Runs;
$mod = new mod_run;
$chrome = new Task\Chrome;
$work = $mod->work($chrome, $runs->get("fx-rw-run"));

echo count($work["events"]), " ", $work["live"] ? "live" : "ended", "\n";
echo $work["events"][0]["kind"], " ", $work["events"][1]["tool"], "\n";
echo strpos($work["events"][1]["input"], "go test") !== false ? "input kept" : "input lost", "\n";
echo $work["thread"], "\n";
echo $work["empty"], "\n";

$live = $mod->work($chrome, $runs->get("fx-rw-live"));
echo count($live["events"]), " ", $live["empty"], "\n";
echo var_export($mod->work($chrome, $runs->get("fx-rw-plain")), true), "\n";
---
3 ended
text Bash
input kept
fx-rw-n1

0 Waiting for the first event.
NULL
