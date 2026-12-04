name: workspace-picker
description: Task\Chrome answers the workspace picker with the workspaces the tree holds a project of, each with its projects and folders and the one the page reads by.
---
<?php

Task\Host::$whoami = "fx-wp-ann";
Task\Host::$folders = [
	Task\Fixture::folder("fx-wp"),
	Task\Fixture::folder("fx-wp/tools"),
	Task\Fixture::folder("fx-wp-alpha/one"),
	Task\Fixture::folder("fx-wp-alpha/one/inner"),
	Task\Fixture::folder("fx-wp-alpha/two"),
	Task\Fixture::folder("fx-wp-beta/tool"),
];

// A page that names no place reads the first workspace, and every workspace
// with a project is one the picker offers.
$chrome = new Task\Chrome;
$picker = $chrome->data()["workspacePicker"];

echo $picker["current"], " ", $picker["here"], " ", var_export($picker["multiple"], true), "\n";

foreach ($picker["spaces"] as $space) {
	echo $space["id"], " ", $space["title"], " ", $space["projectsLabel"], ", ", $space["foldersLabel"], " ", $space["href"], "\n";
}

// A page inside a workspace selects that workspace, whatever the fallback.
$chrome->at("fx-wp-alpha/one/inner");
$picker = $chrome->spaces();

echo $picker["here"], " ", $picker["current"], " ", $picker["selected"]["title"], "\n";

// One workspace holds a project: the picker offers the root and that one
// workspace, with no page of its own selected.
Task\Host::$folders = [Task\Fixture::folder("fx-wp-beta/tool")];

$chrome = new Task\Chrome;
$picker = $chrome->spaces();

echo count($picker["spaces"]), " ", $picker["current"], " ", var_export($picker["multiple"], true), "\n";
---
  true
 Instance 1 project, 1 folder /
fx-wp-alpha Alpha 2 projects, 1 folder /w/fx-wp-alpha
fx-wp-beta fx-wp-beta 1 project, 0 folders /w/fx-wp-beta
fx-wp-alpha fx-wp-alpha Alpha
2  true
