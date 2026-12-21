name: talk
description: Task\Threads\Talk shows a spoken note as its transcript and links the raw recording.
---
<?php

require "ext/autoload.php";

// render draws one message as the pane does.
function render($message) {
	$tpl = new MiniTPL\Template(["modules/threads/templates/", "theme/templates/"]);
	$tpl->load("components/message.tpl");
	$tpl->assign("base", "");
	$tpl->assign("data_message", $message);

	return $tpl->get();
}

// A note the orb left when no agent answered: the body holds the prompt's
// words, the spoken column the transcript, and the audio path the clip.
$db = Task\DB::writer();
$db->query("DELETE FROM comment WHERE id LIKE 'fx-talk-%' OR thread_id LIKE 'fx-talk-%'");
$db->query("DELETE FROM thread WHERE id LIKE 'fx-talk-%'");
$db->query("DELETE FROM user WHERE id LIKE 'fx-talk-%'");
$db->replace("user", ["id" => "fx-talk-u1", "name" => "fx-talk-ann", "role" => "admin", "admin" => 1]);
seed_note($db,[
	"id" => "fx-talk-1",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-talk-u1",
	"user_name" => "fx-talk-ann",
	"body" => "The recording is at voice/2026-11-16T10-00-00.wav, already transcribed as the words above.",
	"mentions" => "",
	"state" => "",
	"audio_path" => "voice/2026-11-16T10-00-00.wav",
	"spoken" => "ship the release",
	"created_at" => "2026-11-16 10:00:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:00:00.000 +0000 UTC",
]);

Task\Host::$whoami = "fx-talk-ann";

$notes = new Task\Threads\Notes;
$chrome = new Task\Chrome;
$seen = new Task\Seen($chrome);
$note = $notes->get("fx-talk-1");
$messages = Task\Threads\Talk::messages($note, [], $chrome, $seen);

echo Task\Threads\Talk::said($note), "\n";
echo Task\Threads\Talk::audio($note), "\n";
echo count($messages), " ", $messages[0]["audio"], "\n";
echo var_export(strpos($messages[0]["body"], "ship the release") !== false, true), "\n";

// A clip whose transcript was posted as the next message is one message.
seed_note($db,[
	"id" => "fx-talk-2",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-talk-u1",
	"user_name" => "fx-talk-ann",
	"body" => "A recording.",
	"mentions" => "",
	"state" => "",
	"audio_path" => "voice/2026-11-16T10-00-01.wav",
	"spoken" => "",
	"created_at" => "2026-11-16 10:01:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:01:00.000 +0000 UTC",
]);
seed_note($db,[
	"id" => "fx-talk-3",
	"channel" => "notes",
	"parent_id" => "fx-talk-2",
	"user_id" => "fx-talk-u1",
	"user_name" => "fx-talk-ann",
	"body" => "ship the release",
	"mentions" => "",
	"state" => "",
	"audio_path" => "",
	"spoken" => "ship the release",
	"created_at" => "2026-11-16 10:01:01.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:01:01.000 +0000 UTC",
]);
$joined = Task\Threads\Talk::messages($notes->get("fx-talk-2"), [$notes->get("fx-talk-3")], $chrome, $seen);
echo count($joined), " ", $joined[0]["audio"], " ", var_export(strpos($joined[0]["body"], "ship the release") !== false, true), "\n";
echo Task\Threads\Talk::opening($notes->get("fx-talk-2"), [$notes->get("fx-talk-3")]), "\n";

// An agent's reply offers a restart once it has ended; a working one does not.
seed_note($db, [
	"id" => "fx-talk-4",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-talk-u1",
	"user_name" => "fx-talk-ann",
	"body" => "what changed",
	"created_at" => "2026-11-16 10:02:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:02:00.000 +0000 UTC",
]);
seed_note($db, [
	"id" => "fx-talk-5",
	"channel" => "notes",
	"parent_id" => "fx-talk-4",
	"user_id" => "fx-talk-u1",
	"user_name" => "claude",
	"body" => "the deploy",
	"state" => "done",
	"run_id" => "fx-talk-run",
	"agent" => "claude",
	"created_at" => "2026-11-16 10:02:01.000 +0000 UTC",
]);
seed_note($db, [
	"id" => "fx-talk-6",
	"channel" => "notes",
	"parent_id" => "fx-talk-4",
	"user_id" => "fx-talk-u1",
	"user_name" => "claude",
	"body" => "",
	"state" => "working",
	"run_id" => "fx-talk-run2",
	"agent" => "claude",
	"created_at" => "2026-11-16 10:02:02.000 +0000 UTC",
]);
echo var_export(Task\Threads\Talk::message($notes->get("fx-talk-5"), $chrome)["can_restart"], true), " ";
echo var_export(Task\Threads\Talk::message($notes->get("fx-talk-6"), $chrome)["can_restart"], true), "\n";

// A run that did not stamp its reply's agent still leaves a restart on it.
seed_note($db, [
	"id" => "fx-talk-7",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-talk-u1",
	"user_name" => "fx-talk-ann",
	"body" => "what else",
	"created_at" => "2026-11-16 10:03:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:03:00.000 +0000 UTC",
]);
seed_note($db, [
	"id" => "fx-talk-8",
	"channel" => "notes",
	"parent_id" => "fx-talk-7",
	"user_id" => "fx-talk-u1",
	"user_name" => "claude",
	"body" => "the rest",
	"state" => "done",
	"run_id" => "fx-talk-run3",
	"created_at" => "2026-11-16 10:03:01.000 +0000 UTC",
]);
$unstamped = Task\Threads\Talk::messages($notes->get("fx-talk-7"), [$notes->get("fx-talk-8")], $chrome, null, [], ["fx-talk-run3" => "fx-talk-8"]);
echo var_export($unstamped[1]["agent"], true), " ", var_export($unstamped[1]["can_restart"], true), "\n";

// A failed answer keeps Restart though its run is not the reader's to see, and
// the reply before it offers Continue.
seed_note($db, [
	"id" => "fx-talk-9",
	"channel" => "notes",
	"parent_id" => "",
	"user_id" => "fx-talk-u1",
	"user_name" => "fx-talk-ann",
	"body" => "restore it and run atkins",
	"created_at" => "2026-11-16 10:04:00.000 +0000 UTC",
	"updated_at" => "2026-11-16 10:04:00.000 +0000 UTC",
]);
seed_note($db, [
	"id" => "fx-talk-10",
	"channel" => "notes",
	"parent_id" => "fx-talk-9",
	"user_id" => "fx-talk-u1",
	"user_name" => "claude",
	"body" => "task-ui was killed while the turn was going; restart it to continue.",
	"state" => "failed",
	"run_id" => "fx-talk-run4",
	"agent" => "claude",
	"created_at" => "2026-11-16 10:04:01.000 +0000 UTC",
]);
$hidden = new Task\Seen($chrome);
$cut = Task\Threads\Talk::messages($notes->get("fx-talk-9"), [$notes->get("fx-talk-10")], $chrome, $hidden);
echo var_export($cut[0]["can_continue"], true), " ", var_export($cut[1]["can_restart"], true), " ", var_export($cut[1]["run"], true), " ", $cut[0]["continue_id"] === "fx-talk-10" ? "continue" : "-", "\n";

// A note written before the user was renamed is still the reader's own.
seed_note($db, [
	"id" => "fx-talk-11",
	"channel" => "notes",
	"parent_id" => "fx-talk-4",
	"user_id" => "fx-talk-u1",
	"user_name" => "fx-talk-renamed",
	"body" => "my own reply",
	"created_at" => "2026-11-16 10:05:00.000 +0000 UTC",
]);
$renamed = Task\Threads\Talk::message($notes->get("fx-talk-11"), $chrome);
echo $renamed["className"], " ", var_export($renamed["mine"], true), "\n";

// A failed answer offers Resume alone: the rerun it replaces asks first.
$shown = Task\Threads\Talk::messages($notes->get("fx-talk-9"), [$notes->get("fx-talk-10")], $chrome);
$html = render($shown[1]);
echo var_export(strpos($html, "Resume</button>") !== false, true), " ", var_export(strpos($html, ">Rerun</button>") === false, true), "\n";

// A live text ending in an ask shows the line, not the form's source.
$asked = Task\Threads\Talk::quote("Shall I?\n\n```ask\nfields:\n  - name: go\n```");
echo var_export(strpos($asked, Task\Threads\Talk::ASK()) !== false, true), " ", var_export(strpos($asked, "name: go") === false, true), "\n";

Task\Host::$whoami = "";
---
ship the release
/artifacts/files/voice/2026-11-16T10-00-00.wav?raw
1 /artifacts/files/voice/2026-11-16T10-00-00.wav?raw
true
1 /artifacts/files/voice/2026-11-16T10-00-01.wav?raw true
ship the release
true false
true true
true true '' continue
said mine true
true true
true true
