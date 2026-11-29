name: Graph
description: A pipeline file draws its targets as a graph, counts the jobs that invoke each target, and holds the standalone targets under a root bubble.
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

echo count($graphs), " ", $graphs[0]["label"], " ", $graphs[0]["file"], "\n";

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
echo $byID["x5"]["label"], " ", $byID["x5"]["sub"], "\n";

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

// The row names the convention and the project; the target drops the kind.
echo Task\Control::kindName("task"), " ", Task\Control::kindName("bake"), " ", Task\Control::shortName("bake:build", "build"), " ", Task\Control::shortName("test", "test"), "\n";
---
1 atkins | web atkins.yml
7 standalone jobs
default standalone /f/internal/acme/web/default
test used from 1 job
build used from 1 job
setup standalone
fmt not listed
4 3 2
7 9
atkins | web/tools /f/internal/acme/web/tools/default
taskfile docker bake build test
