name: thread-fork
description: Task\Threads\Conversation::fork links a thread back to the one it branched from.
---
<?php

require "ext/autoload.php";

// setup.php seeds the parent fx-fork-1 and the branch fx-fork-2 that reads it.
$notes = new Task\Threads\Notes;
$fork = Task\Threads\Conversation::fork($notes->get("fx-fork-2"), $notes);

echo $fork === null ? "none" : $fork["id"] . " " . $fork["title"], "\n";
echo Task\Threads\Conversation::fork($notes->get("fx-fork-1"), $notes) === null ? "none" : "linked", "\n";
---
fx-fork-1 build the site
none
