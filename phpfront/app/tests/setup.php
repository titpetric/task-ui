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
