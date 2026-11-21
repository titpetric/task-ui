name: thread-fork
description: Task\Threads\Conversation::fork links a thread back to the one it branched from.
---
<?php

require "ext/autoload.php";

// A branch of a thread: the parent holds the question, the branch the message
// that named another agent and fork_of the link back.
$db = Task\DB::writer();
$db->query("DELETE FROM note WHERE id LIKE 'fx-fork-%'");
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

$notes = new Task\Threads\Notes;
$fork = Task\Threads\Conversation::fork($notes->get("fx-fork-2"), $notes);

echo $fork === null ? "none" : $fork["id"] . " " . $fork["title"], "\n";
echo Task\Threads\Conversation::fork($notes->get("fx-fork-1"), $notes) === null ? "none" : "linked", "\n";
---
fx-fork-1 build the site
none
