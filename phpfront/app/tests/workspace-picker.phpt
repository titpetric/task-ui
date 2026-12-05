name: workspace-picker
description: Task\Chrome answers the workspace picker with every named workspace, no selection on the index, and the page's own workspace on a workspace page.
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

// The index names no workspace: the picker offers the named workspaces and
// selects none of them.
$_SERVER["REQUEST_URI"] = "/";

$chrome = new Task\Chrome;
$picker = $chrome->data()["workspacePicker"];

echo $picker["current"], " ", $picker["here"], " ", var_export($picker["multiple"], true), " ", var_export($picker["selected"], true), "\n";
echo $picker["count"], " ", $picker["countLabel"], "\n";

foreach ($picker["spaces"] as $space) {
	echo $space["id"], " ", $space["title"], " ", $space["projectsLabel"], ", ", $space["foldersLabel"], " ", $space["href"], "\n";
}

echo count($picker["views"]), "\n";

// A page inside a workspace selects that workspace.
$chrome->at("fx-wp-alpha/one/inner");
$picker = $chrome->spaces();

echo $picker["here"], " ", $picker["current"], " ", $picker["selected"]["title"], "\n";

// A named workspace links its own pages under its own prefix.
foreach ($picker["views"] as $view) {
	echo $view["title"], "=", $view["href"], "\n";
}

// One workspace holds a project: the picker counts it and still selects
// nothing on the index.
Task\Host::$folders = [Task\Fixture::folder("fx-wp-beta/tool")];

$chrome = new Task\Chrome;
$picker = $chrome->spaces();

echo count($picker["spaces"]), " ", $picker["current"], " ", var_export($picker["multiple"], true), " ", $picker["countLabel"], "\n";
---
  true NULL
2 2 workspaces
fx-wp-alpha Alpha 2 projects, 1 folder /w/fx-wp-alpha
fx-wp-beta fx-wp-beta 1 project, 0 folders /w/fx-wp-beta
0
fx-wp-alpha fx-wp-alpha Alpha
Artifacts=/w/fx-wp-alpha/artifacts
Scheduled=/w/fx-wp-alpha/schedules
Threads=/w/fx-wp-alpha/threads
Workflows=/w/fx-wp-alpha/workflows
2  true 2 workspaces
