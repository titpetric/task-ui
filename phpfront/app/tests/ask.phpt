name: ask
description: The Ask page answers from the workspace's index, and names the gap when nothing supports the question.
---
<?php

require "ext/autoload.php";
require "modules/ask/mod_ask.php";

Task\Host::$asks["malta|deploy|8"] = [[
	"path" => "docs/deploy.md",
	"line" => 3,
	"text" => "Run atkins deploy.",
	"ingested_at" => "2026-12-05T10:00:00Z",
	"score" => 0.7,
]];

list($hits, $none) = mod_ask::answers("malta", "deploy", true);

echo count($hits), " ", $hits[0]["path"], ":", $hits[0]["line"], " ", $none === "" ? "answered" : "bad", "\n";

list($hits, $none) = mod_ask::answers("malta", "kubernetes", true);

echo count($hits), " ", $none === mod_ask::NONE ? "gap" : "bad", "\n";

list($hits, $none) = mod_ask::answers("malta", "", true);

echo count($hits), " ", $none === mod_ask::EMPTY ? "empty" : "bad", "\n";

list($hits, $none) = mod_ask::answers("malta", "deploy", false);

echo count($hits), " ", $none === mod_ask::NOINDEX ? "noindex" : "bad", "\n";
---
1 docs/deploy.md:3 answered
0 gap
0 empty
0 noindex
