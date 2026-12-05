name: workspace-nav
description: WorkspaceNav reads the workspace a page belongs to, leaves the index without one, and keeps a workspace visible to a reader limited to a folder inside it.
---
<?php

$users = new Task\User;
$open = $users->byName("fx-wn-open");
$limited = $users->byName("fx-wn-limited");
$stored = $users->byName("fx-wn-stored");

$nav = new Task\WorkspaceNav(null, $open);

echo $nav->current(), "\n";
echo implode(",", $nav->rows()), "\n";
echo $nav->current("fx-wp-beta"), "\n";

// A reader limited to one project of a workspace still sees the workspace.
$nav = new Task\WorkspaceNav(null, $limited);

echo implode(",", $nav->rows()), "\n";
echo $nav->current(), "\n";

// A stored choice is the user's default, not the workspace the index opens on.
$nav = new Task\WorkspaceNav(null, $stored);
echo $nav->current(), "\n";

// A page under /w/ names the workspace it is about.
$base = Task\Host::$base;
$uri = isset($_SERVER["REQUEST_URI"]) ? $_SERVER["REQUEST_URI"] : "";
Task\Host::$base = "";
$_SERVER["REQUEST_URI"] = "/w/fx-wp-alpha/workflows";

$nav = new Task\WorkspaceNav(null, $stored);
echo $nav->current(), "\n";

Task\Host::$base = $base;
$_SERVER["REQUEST_URI"] = $uri;
---

fx-wp-alpha,fx-wp-beta
fx-wp-beta
fx-wp-beta


fx-wp-alpha
