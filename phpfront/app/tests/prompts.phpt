name: prompts
description: The prompts page leaves a managed AGENTS.md out of the editor and lists the defaults a workspace starts with.
---
<?php

require "ext/autoload.php";
require "modules/prompts/mod_prompts.php";

// The file editor opens every prompt file but the one task-ui renders.
$rows = [
	["name" => "AGENTS.md", "editable" => true],
	["name" => "context.md", "editable" => true],
];

$out = mod_prompts::managed($rows);

echo (int)$out[0]["editable"], (int)$out[1]["editable"], "\n";

// Every workspace starts with the same files, in the order a run reads them.
$defaults = mod_prompts::defaults();

echo count($defaults), " ", $defaults[0]["name"], " ", $defaults[1]["name"], "\n";
---
01
7 AGENTS.md prompts/context.md
