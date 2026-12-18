<?php

// The suite's database is migrated by tools/testdb.sh before the fixtures run.
// Seed the rows every fixture reads here, through a DAO; a fixture reads and
// never writes.

$db = Task\DB::writer();

// A thread and the branch a mention made of it, for thread-fork.phpt.
seed_note($db,[
	"id" => "fx-fork-1",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-fork-u1",
	"user_name" => "fx-fork-ann",
	"body" => "build the site",
	"mentions" => "",
	"state" => "",
	"workspace_id" => "infra",
	"dir" => "infra",
	"created_at" => "2026-11-16 10:00:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:00:00.000 +0000 UTC",
]);
seed_note($db,[
	"id" => "fx-fork-2",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-fork-u1",
	"user_name" => "fx-fork-ann",
	"body" => "> fx-fork-ann wrote:\n> build the site\n\n@consuela take the database",
	"mentions" => " consuela ",
	"state" => "open",
	"workspace_id" => "infra",
	"dir" => "infra",
	"fork_of" => "fx-fork-1",
	"agent" => "consuela",
	"created_at" => "2026-11-16 10:01:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:01:00.000 +0000 UTC",
]);

// A reader and the workspaces the picker lists, for workspace-picker.phpt.
$db->replace("user", [
	"id" => "fx-wp-u1",
	"name" => "fx-wp-ann",
	"role" => "runner",
	"folders" => '["fx-wp-alpha","fx-wp-alpha/one","fx-wp-alpha/one/inner","fx-wp-alpha/two","fx-wp-beta","fx-wp-beta/tool"]',
]);
$db->replace("workspace", [
	"id" => "fx-wp-w1",
	"folder" => "fx-wp-alpha",
	"title" => "Alpha",
	"sort" => 1,
]);
$db->replace("workspace", [
	"id" => "fx-wp-w2",
	"folder" => "fx-wp-beta",
	"sort" => 2,
]);

// Readers for workspace-nav.phpt: one sees both workspaces, one a project of
// one, and one whose pages open on a stored choice.
$db->replace("user", [
	"id" => "fx-wn-u1",
	"name" => "fx-wn-open",
	"role" => "runner",
	"folders" => '["fx-wp-alpha","fx-wp-beta"]',
]);
$db->replace("user", [
	"id" => "fx-wn-u2",
	"name" => "fx-wn-limited",
	"role" => "runner",
	"folders" => '["fx-wp-beta/project"]',
]);
$db->replace("user", [
	"id" => "fx-wn-u3",
	"name" => "fx-wn-stored",
	"role" => "runner",
	"folders" => '["fx-wp-alpha","fx-wp-beta"]',
]);
$db->replace("user_setting", [
	"user_id" => "fx-wn-u3",
	"name" => "workspace",
	"value" => "fx-wp-beta",
]);

// A thread with a live Claude session, for threads.phpt.
$db->replace("live_session", [
	"thread_id" => "fx-th-live",
	"state" => "active",
]);

// Runs inside the day, inside the week and outside it, for dashboard.phpt.
$runs = [
	["id" => "fx-dash-r1", "folder" => "internal", "job" => "build", "dir" => "", "user_name" => "fx-dash-ann", "state" => "ok", "ago" => "-3600s"],
	["id" => "fx-dash-r2", "folder" => "internal", "job" => "build", "dir" => "", "user_name" => "fx-dash-ann", "state" => "failed", "ago" => "-7200s"],
	["id" => "fx-dash-r3", "folder" => "atlas/src/app", "job" => "test", "dir" => "", "user_name" => "fx-dash-bob", "state" => "ok", "ago" => "-172800s"],
	["id" => "fx-dash-r4", "folder" => "atlas/src/app", "job" => "test", "dir" => "", "user_name" => "fx-dash-bob", "state" => "ok", "ago" => "-691200s"],
];

foreach ($runs as $run) {
	$run["started_at"] = \DateTime::now()->add(\Time\Duration::parse($run["ago"]))->format(Task\Clock::STORED);
	unset($run["ago"]);
	$db->replace("run", $run);
}

// A prompt thread a kill cut, and the runs of its workspace the dashboard
// groups: build twice with one failure, a test, and the killed prompt.
seed_note($db, [
	"id" => "fx-kill-1",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-kill-u1",
	"user_name" => "fx-kill-ann",
	"body" => "restart the deploy",
	"workspace_id" => "fx-kill-ws",
	"dir" => "fx-kill-ws/app",
	"created_at" => "2026-12-08 09:00:00.000 +0000 UTC",
	"updated_at" => "2026-12-08 09:00:00.000 +0000 UTC",
]);
seed_note($db, [
	"id" => "fx-kill-2",
	"channel" => "notes",
	"parent_id" => "fx-kill-1",
	"user_id" => "fx-kill-u1",
	"user_name" => "claude",
	"body" => "task-ui was killed while the turn was going; restart it to continue.",
	"state" => "failed",
	"run_id" => "fx-kill-run",
	"created_at" => "2026-12-08 09:01:00.000 +0000 UTC",
]);
$db->replace("user", ["id" => "fx-kill-u1", "name" => "fx-kill-ann", "role" => "admin", "admin" => 1]);
$db->replace("workspace", ["id" => "fx-kill-ws", "folder" => "fx-kill-ws", "sort" => 97]);

foreach ([
	["id" => "fx-kill-r1", "job" => "build", "state" => "ok", "ago" => "-7200s"],
	["id" => "fx-kill-r2", "job" => "build", "state" => "failed", "ago" => "-3600s"],
	["id" => "fx-kill-r3", "job" => "test", "state" => "ok", "ago" => "-1800s"],
	["id" => "fx-kill-run", "job" => "@claude-prompt", "state" => "killed", "ago" => "-900s", "user_name" => "claude"],
] as $run) {
	$run["folder"] = "fx-kill-ws/app";
	$run["dir"] = "";
	$run["user_name"] = $run["user_name"] ?? "fx-kill-ann";
	$run["started_at"] = \DateTime::now()->add(\Time\Duration::parse($run["ago"]))->format(Task\Clock::STORED);
	unset($run["ago"]);
	$db->replace("run", $run);
}

// The users the dashboard panel opens on, and one act of theirs at the start
// of today, so the panel's day never depends on when the suite runs.
$db->replace("user", ["id" => "fx-panel-u1", "name" => "fx-panel-ann", "role" => "runner"]);
$db->replace("run", [
	"id" => "scope-run-today",
	"folder" => "fx-scope-a/x",
	"job" => "build",
	"dir" => "",
	"user_name" => "fx-scope-ann",
	"state" => "ok",
	"workspace_id" => "scope-ws-a",
	"started_at" => \DateTime::now()->format("2006-01-02") . " 00:00:45.000 +0000 UTC",
]);
$db->replace("run", [
	"id" => "fx-panel-r1",
	"folder" => "internal",
	"job" => "build",
	"dir" => "",
	"user_id" => "fx-panel-u1",
	"user_name" => "fx-panel-ann",
	"state" => "ok",
	"started_at" => \DateTime::now()->format("2006-01-02") . " 00:00:30.000 +0000 UTC",
]);

// Two workspaces and a row of each kind in both, for scope.phpt.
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

// Model resources, combos and internal-scope secrets, for models.phpt.
$modelsNow = Task\Clock::stamp();
$db->replace("model_resource", [
	"id" => "fx-models-r1",
	"name" => "fx-models-gpu",
	"provider" => "openapi",
	"base_url" => "http://gpu:8080/v1",
	"model" => "qwen3-coder",
	"default_resource" => 1,
	"created_at" => $modelsNow,
	"updated_at" => $modelsNow,
]);
$db->replace("model_resource", [
	"id" => "fx-models-r2",
	"name" => "fx-models-cloud",
	"provider" => "openrouter",
	"model" => "deepseek/deepseek-v4.1-flash-1017",
	"default_resource" => 0,
	"created_at" => $modelsNow,
	"updated_at" => $modelsNow,
]);
$db->replace("harness_model", [
	"id" => "fx-models-c1",
	"name" => "fx-models-qwen",
	"harness" => "claude",
	"model_id" => "fx-models-r1",
	"default_combo" => 1,
	"created_at" => $modelsNow,
	"updated_at" => $modelsNow,
]);
$db->replace("harness_model", [
	"id" => "fx-models-c2",
	"name" => "fx-models-cloud",
	"harness" => "pi",
	"model_id" => "fx-models-r2",
	"default_combo" => 0,
	"created_at" => $modelsNow,
	"updated_at" => $modelsNow,
]);
foreach ([
	["id" => "fx-models-s-ws", "scope" => "workspace:fx-models-ws", "name" => "MODEL_FIXTURE", "content" => ""],
	["id" => "fx-models-s-agent", "scope" => "agent:fx-models-u1", "name" => "api_key", "content" => "agent-armour"],
	["id" => "fx-models-s-model", "scope" => "model:fx-models-r1", "name" => "api_key", "content" => "model-armour"],
	["id" => "fx-models-s-int", "scope" => "integration:fx-models", "name" => "MODEL_FIXTURE", "content" => ""],
	["id" => "fx-models-s-user", "scope" => "user:fx-models-u1", "name" => "MODEL_FIXTURE", "content" => ""],
] as $secret) {
	$secret["created_at"] = $modelsNow;
	$secret["updated_at"] = $modelsNow;
	$db->replace("secret", $secret);
}
