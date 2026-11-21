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
