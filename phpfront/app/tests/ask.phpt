name: ask
description: The Ask page scopes a question, answers with sources that name their project, and names the gap when nothing supports it.
---
<?php

require "ext/autoload.php";
require "modules/ask/mod_ask.php";

Task\Host::$asks["malta|deploy|40"] = [[
	"workspace" => "malta",
	"project" => "deploy",
	"prefix" => "malta/deploy",
	"path" => "malta/deploy/README.md",
	"line" => 3,
	"end" => 3,
	"text" => "Run atkins deploy.",
	"ingested_at" => "2026-12-05T10:00:00Z",
	"score" => 0.7,
]];

$scope = ["workspace" => "malta", "project" => "", "limit" => 8, "query" => "deploy"];
list($hits, $none) = mod_ask::answers($scope, true);

echo count($hits), " ", $hits[0]["rel"], ":", $hits[0]["lines"], " ", $hits[0]["project"], " ", $none === "" ? "answered" : "bad", "\n";
echo $hits[0]["href"], "\n";
echo strpos($hits[0]["html"], "<p>Run atkins deploy.</p>") !== false ? "html" : "bad", "\n";

$scope = mod_ask::route("project:deploy limit:3 how deploy", "malta", ["malta"]);

echo $scope["workspace"], " ", $scope["project"], " ", $scope["limit"], " ", $scope["query"], "\n";

$scope = mod_ask::route("workspace:elsewhere q", "malta", ["malta"]);

echo $scope["workspace"], "\n";

$scope = ["workspace" => "malta", "project" => "nginx", "limit" => 8, "query" => "deploy"];
list($hits, $none) = mod_ask::answers($scope, true);

echo count($hits), " ", $none === mod_ask::NONE ? "gap" : "bad", "\n";

list($hits, $none) = mod_ask::answers(["workspace" => "malta", "project" => "", "limit" => 8, "query" => "kubernetes"], true);

echo count($hits), " ", $none === mod_ask::NONE ? "gap" : "bad", "\n";

list($hits, $none) = mod_ask::answers(["workspace" => "malta", "project" => "", "limit" => 8, "query" => ""], true);

echo count($hits), " ", $none === mod_ask::EMPTY ? "empty" : "bad", "\n";

list($hits, $none) = mod_ask::answers(["workspace" => "malta", "project" => "", "limit" => 8, "query" => "deploy"], false);

echo count($hits), " ", $none === mod_ask::NOINDEX ? "noindex" : "bad", "\n";
---
1 README.md:3 deploy answered
/files/malta/deploy/README.md
html
malta deploy 3 how deploy
malta
0 gap
0 gap
0 empty
0 noindex
