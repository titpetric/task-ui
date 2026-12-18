name: thread-work
description: Task\Threads\Work groups a thread's events by the message that started each run.
---
<?php

require "ext/autoload.php";

$db = Task\DB::writer();
$db->query("DELETE FROM comment WHERE id LIKE 'fx-work-%' OR thread_id LIKE 'fx-work-%'");
$db->query("DELETE FROM thread WHERE id LIKE 'fx-work-%'");
$db->query("DELETE FROM comment_event WHERE comment_id LIKE 'fx-work-%'");
$db->query("DELETE FROM user WHERE id LIKE 'fx-work-%'");
$db->replace("user", ["id" => "fx-work-u1", "name" => "fx-work-ann", "role" => "admin", "admin" => 1]);
seed_note($db,[
	"id" => "fx-work-n1",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-work-u1",
	"user_name" => "fx-work-ann",
	"body" => "why did the build fail",
	"mentions" => "",
	"state" => "working",
	"run_id" => "fx-work-r1",
	"workspace_id" => "fx-work-ws",
	"dir" => "fx-work/app",
	"created_at" => "2026-11-16 10:00:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:00:00.000 +0000 UTC",
]);
seed_note($db,[
	"id" => "fx-work-n2",
	"channel" => "notes",
	"parent_id" => "fx-work-n1",
	"user_id" => "fx-work-u1",
	"user_name" => "fx-work-ann",
	"body" => "and the tests",
	"mentions" => "",
	"state" => "done",
	"created_at" => "2026-11-16 10:01:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:01:00.000 +0000 UTC",
]);
seed_event($db,[
	"id" => "fx-work-e1", "note_id" => "fx-work-n1", "run_id" => "fx-work-r1",
	"question_id" => "fx-work-n1", "seq" => 1, "kind" => "text",
	"tool_id" => "", "body" => "**on it**", "data" => "{}",
]);
seed_event($db,[
	"id" => "fx-work-e2", "note_id" => "fx-work-n1", "run_id" => "fx-work-r1",
	"question_id" => "fx-work-n1", "seq" => 2, "kind" => "tool_use",
	"tool_id" => "t1", "body" => "", "data" => "{\"name\":\"Bash\",\"input\":{\"command\":\"go test ./...\"}}",
]);
seed_event($db,[
	"id" => "fx-work-e3", "note_id" => "fx-work-n1", "run_id" => "fx-work-r1",
	"question_id" => "fx-work-n1", "seq" => 3, "kind" => "tool_result",
	"tool_id" => "t1", "body" => "ok", "data" => "{\"is_error\":false}",
]);
seed_event($db,[
	"id" => "fx-work-e6", "note_id" => "fx-work-n1", "run_id" => "fx-work-r1",
	"question_id" => "fx-work-n1", "seq" => 4, "kind" => "tool_use",
	"tool_id" => "t2", "body" => "", "data" => "{\"name\":\"Task\",\"input\":{\"description\":\"check the API\",\"subagent_type\":\"Explore\",\"prompt\":\"look\"}}",
]);
seed_event($db,[
	"id" => "fx-work-e7", "note_id" => "fx-work-n1", "run_id" => "fx-work-r1",
	"question_id" => "fx-work-n1", "seq" => 5, "kind" => "tool_result",
	"tool_id" => "t2", "body" => "found it", "data" => "{\"is_error\":false}",
]);
seed_event($db,[
	"id" => "fx-work-e4", "note_id" => "fx-work-n1", "run_id" => "fx-work-r2",
	"question_id" => "fx-work-n2", "seq" => 1, "kind" => "error",
	"tool_id" => "", "body" => "it ran out of disk", "data" => "{}",
]);
seed_event($db,[
	"id" => "fx-work-e5", "note_id" => "fx-work-n1", "run_id" => "fx-work-r2",
	"question_id" => "fx-work-n2", "seq" => 2, "kind" => "status",
	"tool_id" => "", "body" => "Running Bash", "data" => "{\"state\":\"tool\",\"tool\":\"Bash\"}",
]);

$notes = new Task\Threads\Notes(Task\DB::writer());
$chrome = new Task\Chrome;
$events = $notes->events("fx-work-n1");
$work = Task\Threads\Work::byQuestion($events, $chrome);
$messages = Task\Threads\Talk::messages($notes->get("fx-work-n1"), [$notes->get("fx-work-n2")], $chrome, null, $work);

echo count($events), "\n";
echo count($work["fx-work-n1"]), " ", count($work["fx-work-n2"]), "\n";
echo $work["fx-work-n1"][0]["events"][0]["kind"], " ", var_export(strpos($work["fx-work-n1"][0]["events"][0]["prose"], "on it") !== false, true), "\n";
echo $work["fx-work-n1"][0]["events"][1]["tool"], " ", var_export(strpos($work["fx-work-n1"][0]["events"][1]["input"], "go test") !== false, true), "\n";
$agent = $work["fx-work-n1"][0]["agents"][0];
echo count($work["fx-work-n1"][0]["agents"]), " ", $agent["task"], " ", $agent["kind"], " ", $agent["state"], " ", $agent["result"], "\n";
echo var_export($work["fx-work-n2"][0]["events"][0]["error"], true), "\n";
echo $work["fx-work-n2"][0]["status"]["body"], " ", $work["fx-work-n2"][0]["status"]["state"], " ", $work["fx-work-n2"][0]["status"]["tool"], "\n";
echo count($work["fx-work-n2"][0]["events"]), " ", $work["fx-work-n2"][0]["events"][0]["seq"], "\n";
echo count($messages[0]["work"]), " ", count($messages[1]["work"]), "\n";

// A live run carries the text it printed and the tools it called; a thread
// sums both over every run.
echo $work["fx-work-n1"][0]["tools"], " ", var_export(strpos($work["fx-work-n1"][0]["progress"], "on it") !== false, true), " ", var_export(strpos($work["fx-work-n1"][0]["stats"], "2 tool calls") !== false, true), "\n";

// The trace is the agent's: a question somebody wrote carries neither the work nor its state.
echo "[", $messages[0]["working_view"]["label"], "]", " ", count($messages[0]["work"]), "\n";

// The working answer draws the run's state, text and tools inside its bubble.
seed_note($db,[
	"id" => "fx-work-n7",
	"channel" => "notes",
	"parent_id" => "fx-work-n1",
	"user_id" => "fx-work-u1",
	"user_name" => "fx-work-ann",
	"agent" => "claude",
	"body" => "",
	"mentions" => "",
	"state" => "working",
	"run_id" => "fx-work-r1",
	"created_at" => "2026-11-16 10:06:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:06:00.000 +0000 UTC",
]);
$answer = [$notes->get("fx-work-n7")];
$live = Task\Threads\Conversation::answers($notes->get("fx-work-n1"), $answer, $work);
$liveTalk = Task\Threads\Talk::messages($notes->get("fx-work-n1"), $answer, $chrome, null, $work, $live);
echo $liveTalk[1]["working_view"]["label"], " ", $liveTalk[1]["working_view"]["tools"], " ", count($liveTalk[1]["working_view"]["agents"]), " ", var_export(strpos($liveTalk[1]["working_view"]["progress"], "on it") !== false, true), " ", var_export(strpos($liveTalk[1]["working_view"]["progressHtml"], "on it") !== false, true), "\n";
$usage = Task\Threads\Work::usage($events);
echo $usage["tools"], " ", $usage["tokens"], " ", $usage["output"], "\n";

// The reply a run wrote is the agent's, not the question that started the run.
seed_note($db,[
	"id" => "fx-work-n4",
	"channel" => "notes",
	"parent_id" => "fx-work-n1",
	"user_id" => "fx-work-u1",
	"user_name" => "fx-work-ann",
	"body" => "the tests pass",
	"mentions" => "",
	"state" => "",
	"run_id" => "fx-work-r1",
	"created_at" => "2026-11-16 10:03:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:03:00.000 +0000 UTC",
]);
$replies = [$notes->get("fx-work-n2"), $notes->get("fx-work-n4")];
$answers = Task\Threads\Conversation::answers($notes->get("fx-work-n1"), $replies, $work);
$talk = Task\Threads\Talk::messages($notes->get("fx-work-n1"), $replies, $chrome, null, $work, $answers);

echo count($answers), " ", var_export($talk[0]["agent"], true), " ", var_export($talk[1]["agent"], true), " ", var_export($talk[2]["agent"], true), "\n";
echo count($talk[0]["work"]), " ", count($talk[1]["work"]), " ", count($talk[2]["work"]), "\n";
echo $talk[0]["className"], " | ", $talk[2]["className"], "\n";

// The answer carries the run, so the question no longer shows it working.
echo var_export($talk[0]["working"], true), " ", var_export($talk[0]["run"], true), " ", $talk[2]["run"], "\n";

// A thread with no transcript still names its answer by the run both hold.
seed_note($db,[
	"id" => "fx-work-n5", "channel" => "notes", "parent_id" => "",
	"user_id" => "fx-work-u1", "user_name" => "fx-work-ann", "body" => "no transcript",
	"mentions" => "", "state" => "done", "run_id" => "fx-work-r5",
	"created_at" => "2026-11-16 10:04:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:04:00.000 +0000 UTC",
]);
seed_note($db,[
	"id" => "fx-work-n6", "channel" => "notes", "parent_id" => "fx-work-n5",
	"user_id" => "fx-work-u1", "user_name" => "fx-work-ann", "body" => "the answer",
	"mentions" => "", "state" => "", "run_id" => "fx-work-r5",
	"created_at" => "2026-11-16 10:05:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:05:00.000 +0000 UTC",
]);
$quiet = Task\Threads\Conversation::answers($notes->get("fx-work-n5"), [$notes->get("fx-work-n6")], []);
$said = Task\Threads\Talk::messages($notes->get("fx-work-n5"), [$notes->get("fx-work-n6")], $chrome, null, [], $quiet);

echo count($quiet), " ", var_export($said[1]["agent"], true), " ", var_export($said[0]["run"], true), "\n";

// A working thread carries the run it may end, and the last status as its state.
$db->query("DELETE FROM run WHERE id LIKE 'fx-work-%'");
$db->replace("run", [
	"id" => "fx-work-r9", "folder" => "fx-work/app", "job" => "@claude-prompt",
	"user_id" => "fx-work-u1", "user_name" => "fx-work-ann", "state" => "running",
	"started_at" => "2026-11-16 10:02:00.000 +0000 UTC",
	"created_at" => "2026-11-16 10:02:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:02:00.000 +0000 UTC",
]);
seed_note($db,[
	"id" => "fx-work-n3",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-work-u1",
	"user_name" => "fx-work-ann",
	"body" => "still going",
	"mentions" => "",
	"state" => "working",
	"run_id" => "fx-work-r9",
	"created_at" => "2026-11-16 10:02:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:02:00.000 +0000 UTC",
]);
$status = Task\Threads\Conversation::status($notes->get("fx-work-n3"), [], $chrome, []);

echo var_export($status["working"], true), " ", $status["run"], " ", $status["started"], " ", var_export($status["can_end"], true), "\n";

// A working row names the run its reader may stop; a finished thread names none.
Task\Host::$whoami = "fx-work-ann";
$chrome = new Task\Chrome;
$row = Task\Threads\Timeline::row($notes->get("fx-work-n3"), [], $chrome);
$done = Task\Threads\Timeline::row($notes->get("fx-work-n2"), [], $chrome);
Task\Host::$whoami = "";

echo var_export($row["working"], true), " ", var_export($row["can_end"], true), " ", $row["run"], "\n";
echo var_export($done["working"], true), " ", var_export($done["can_end"], true), " ", $done["state"], "\n";

$notes->forget("fx-work-n1");
echo count($notes->events("fx-work-n1")), "\n";
---
7
1 1
text true
Bash true
1 check the API Explore done found it
true
Running Bash tool Bash
1 1
0 0
2 true true
[] 0
Working 2 1 true true
2 0 0
1 false false true
0 0 1
said | said agent
false '' fx-work-r1
1 true ''
true fx-work-r9 1794823320000 false
true true fx-work-r9
false false done
0
