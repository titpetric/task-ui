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
echo $byID["j0"]["label"], " ", $byID["j0"]["sub"], " ", $byID["j0"]["href"], "\n";
echo $byID["j1"]["label"], " ", $byID["j1"]["sub"], "\n";
echo $byID["j2"]["label"], " ", $byID["j2"]["sub"], "\n";
echo $byID["j3"]["label"], " ", $byID["j3"]["sub"], "\n";
echo $byID["x4"]["label"], " ", $byID["x4"]["sub"], "\n";
echo $byID["j1"]["job"], " ", $byID["j1"]["folder"], " ", $byID["j1"]["can"] ? "can" : "no", "\n";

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
echo $one["label"], " ", $one["nodes"][0]["href"], "\n";

// A step that calls another job draws an invoke edge without depends_on.
$called = $group;
$called["jobs"] = [job("default", "default"), job("build", "build")];
$called["jobs"][0]["invokes"] = [["text" => "build"]];
$one = Task\Graph::graph($called, []);
echo count($one["links"]), " ", $one["nodes"][1]["sub"], "\n";

// A namespaced job keeps its whole ID: ci:daily is not the job "daily".
$namespaced = $group;
$namespaced["jobs"] = [job("ci:daily", "daily")];
$one = Task\Graph::graph($namespaced, []);
echo $one["nodes"][0]["label"], " ", $one["nodes"][0]["job"], " ", $one["nodes"][0]["what"], "\n";

// A call to a job the drawing does not hold stays its own target: bake calls
// bake:build, which must not become the job named build.
$hidden = $group;
$hidden["jobs"] = [job("bake", "bake"), job("build", "build")];
$hidden["jobs"][0]["invokes"] = [["text" => "bake:build", "found" => true, "id" => "bake:build", "name" => "build", "dir" => ""]];
$one = Task\Graph::graph($hidden, []);
$byID = [];

foreach ($one["nodes"] as $node) {
	$byID[$node["id"]] = $node;
}

echo count($one["nodes"]), " ", $byID["x2"]["label"], " ", $one["links"][0]["target"], "\n";

// The row names the convention and the project; the workflow tree groups a target under its prefix.
echo Task\Control::kindName("task"), " ", Task\Control::kindName("bake"), " ", Task\Control::shortName("bake:build", "build"), " ", Task\Control::shortName("test", "test"), "\n";
---
1 pipelines  1
5 no side
default default /f/acme/web/default
test used from 1 job
build used from 1 job
setup standalone
fmt not listed
test acme/web can
web default|build|setup|test 0
0 3 0
5 3
atkins | web/tools /f/acme/web/tools/default
1 used from 1 job
ci:daily ci:daily acme/web / ci:daily
3 bake:build x2
taskfile docker bake build test
