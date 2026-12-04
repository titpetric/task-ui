name: Graph
description: A pipeline file draws its targets as a graph, counts the jobs that invoke each target, and draws an edge from each target to what its steps call.
---
<?php

require "ext/autoload.php";

// job is a job of a Jobs row as the host answers it.
function job($id, $name, $depends = []) {
	$out = [
		"id" => $id,
		"name" => $name,
		"dir" => "",
		"kind" => "atkins",
		"source" => "atkins.yml",
		"aliases" => [],
		"depends" => [],
	];

	foreach ($depends as $text) {
		$out["depends"][] = ["text" => $text];
	}

	return $out;
}

$group = [
	"kind" => "atkins",
	"note" => "atkins.yml",
	"source" => "atkins.yml",
	"dir" => "",
	"targets" => true,
	"folder" => ["id" => "acme/web", "rel" => "", "allow" => [], "hours" => ""],
	"jobs" => [
		job("default", "default", ["test", "build"]),
		job("test", "test", ["fmt"]),
		job("build", "build"),
		job("setup", "setup"),
	],
];

$graphs = Task\Graph::of([$group, ["kind" => "make", "targets" => true]], []);

echo count($graphs), " ", $graphs[0]["label"], " ", $graphs[0]["file"], " ", count($graphs[0]["files"]), "\n";

$nodes = $graphs[0]["nodes"];
$links = $graphs[0]["links"];
$byID = [];

foreach ($nodes as $node) {
	$byID[$node["id"]] = $node;
}

echo count($nodes), " ", isset($byID["standalone"]) ? $byID["standalone"]["label"] : "no side", "\n";
echo $byID["j1"]["label"], " ", $byID["j1"]["sub"], " ", $byID["j1"]["href"], "\n";
echo $byID["j2"]["label"], " ", $byID["j2"]["sub"], "\n";
echo $byID["j3"]["label"], " ", $byID["j3"]["sub"], "\n";
echo $byID["j4"]["label"], " ", $byID["j4"]["sub"], "\n";
echo $byID["x5"]["label"], " ", $byID["x5"]["sub"], "\n";

// The mobile button is the default job first, then the rest, with the rest
// of the actions under the [...].
$file = $graphs[0]["files"][0];
$shown = [];

foreach ($file["shown"] as $action) {
	$shown[] = $action["label"];
}

echo $file["name"], " ", implode("|", $shown), " ", count($file["more"]), "\n";

$kinds = ["root" => 0, "invoke" => 0, "standalone" => 0];

foreach ($links as $link) {
	$kinds[$link["kind"]]++;
}

echo $kinds["root"], " ", $kinds["invoke"], " ", $kinds["standalone"], "\n";

$decoded = json_decode($graphs[0]["json"], true);
echo count($decoded["nodes"]), " ", count($decoded["links"]), "\n";

// A source read on a directory inside the project names the directory.
$browse = $group;
$browse["folder"]["rel"] = "tools";
$browse["jobs"] = [$group["jobs"][0]];
$browse["jobs"][0]["dir"] = "tools";
$one = Task\Graph::graph($browse, []);
echo $one["label"], " ", $one["nodes"][1]["href"], "\n";

// A step that calls another job draws an invoke edge without depends_on.
$called = $group;
$called["jobs"] = [job("default", "default"), job("build", "build")];
$called["jobs"][0]["invokes"] = [["text" => "build"]];
$one = Task\Graph::graph($called, []);
echo count($one["links"]), " ", $one["nodes"][2]["sub"], "\n";

// The row names the convention and the project; the target drops the kind.
echo Task\Control::kindName("task"), " ", Task\Control::kindName("bake"), " ", Task\Control::shortName("bake:build", "build"), " ", Task\Control::shortName("test", "test"), "\n";
---
1 pipelines  1
6 no side
default default /f/internal/acme/web/default
test used from 1 job
build used from 1 job
setup standalone
fmt not listed
web default|build|setup|test 0
4 3 0
6 7
atkins | web/tools /f/internal/acme/web/tools/default
3 used from 1 job
taskfile docker bake build test
