name: sidebar needs
description: Task\Sidebar keeps out a row whose module waits for a configuration that is not in place, and lists it once that is.
---
<?php

// A module that needs Claude or an integration says so, and the row appears
// when the configuration does. The two are read at draw time, so a page
// needs no restart to show the row an admin has just configured.

function mod($name, $title, $href, $needs) {
	$module = new Task\Module;
	$module->setName($name);
	$module->setTitle($title);
	$module->setIcon("box");
	$module->setSideBarHref($href);
	$module->setSideBarRule("");
	$module->enableSideBar();

	if ($needs !== "") {
		$module->setSideBarNeeds($needs);
	}

	return $module;
}

$modules = [
	mod("taskui/always", "Always", "/fx-sn/always", ""),
	mod("taskui/claude", "Claude", "/fx-sn/claude", "claude"),
	mod("taskui/beszel", "Beszel", "/fx-sn/beszel", "beszel"),
];

$sidebar = new Task\Sidebar(null, $modules);
$runner = new Task\Model\User(["id" => "fx-sn-u1", "name" => "fx-sn-ann", "role" => "runner"]);
$policy = new Task\Policy(["module" => Task\Policy::ALLOW()]);
$access = new Task\Access($runner, $policy);

function shown($sidebar, $access) {
	$out = [];

	foreach ($sidebar->items($access, "/fx-sn/always") as $item) {
		$out[] = $item["title"];
	}

	return implode(",", $out);
}

Task\Host::$claude = false;
Task\Host::$integrations = [["id" => "beszel", "configured" => false]];
echo shown($sidebar, $access), "\n";

Task\Host::$claude = true;
echo shown($sidebar, $access), "\n";

Task\Host::$integrations = [["id" => "beszel", "configured" => true]];
echo shown($sidebar, $access), "\n";
---
Always
Always,Claude
Always,Claude,Beszel
