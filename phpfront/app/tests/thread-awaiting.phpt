name: thread-awaiting
description: A failed-run triage waits for its starter while its last message is the agent's and its run is not working.
---
<?php

require "ext/autoload.php";
require "code/Task/Threads/Timeline.php";

$thread = new Task\Threads\Note(["id" => "n1", "origin" => "failure", "state" => "done"]);
$ask = new Task\Threads\Note(["id" => "n2", "parent_id" => "n1", "user_name" => "claude", "agent" => "claude", "body" => "the action list"]);
$answer = new Task\Threads\Note(["id" => "n3", "parent_id" => "n1", "user_name" => "ops", "body" => "go ahead"]);

echo var_export(Task\Threads\Timeline::awaiting($thread, [$ask]), true), "\n";
echo var_export(Task\Threads\Timeline::awaiting($thread, [$ask, $answer]), true), "\n";
echo var_export(Task\Threads\Timeline::awaiting($thread, []), true), "\n";

$thread->setState(Task\Note::WORKING());
echo var_export(Task\Threads\Timeline::awaiting($thread, [$ask]), true), "\n";
$thread->setState("done");

$note = new Task\Threads\Note(["id" => "n4", "origin" => "workspace", "state" => "done"]);
echo var_export(Task\Threads\Timeline::awaiting($note, [$ask]), true), "\n";
---
true
false
false
false
false
