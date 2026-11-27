<?php

// The suite's database is migrated by tools/testdb.sh before the fixtures run.
// Seed the rows every fixture reads here, through a DAO; a fixture reads and
// never writes.

$db = Task\DB::writer();

// A thread and the branch a mention made of it, for thread-fork.phpt.
$db->replace("note", [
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
$db->replace("note", [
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
	"role" => "admin",
	"admin" => 1,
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

// A thread with a live Claude session, for threads.phpt.
$db->replace("live_session", [
	"thread_id" => "fx-th-live",
	"state" => "active",
]);
