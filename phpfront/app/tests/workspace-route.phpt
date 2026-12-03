name: workspace-route
description: Route scopes the main pages under /w/<folder>, leaves the instance's own pages alone, and reads the folder back off a path.
---
<?php

Task\Host::$base = "/development";
Task\Route::workspace("fx-wr");

echo Task\Route::href("/"), "\n";
echo Task\Route::href("/workflows"), "\n";
echo Task\Route::href("/workflows/new?x=1"), "\n";
echo Task\Route::href("/?view=users"), "\n";
echo Task\Route::href("/settings"), "\n";
echo Task\Route::href("/f/malta"), "\n";
echo Task\Route::unscoped("/w/fx-wr/workflows/01HZ"), " ", Task\Route::unscoped("/w/fx-wr"), " ", Task\Route::unscoped("/settings"), "\n";
echo var_export(Task\Sidebar::active("/workflows", "/w/fx-wr/workflows/01HZ"), true), " ", var_export(Task\Sidebar::active("/threads", "/w/fx-wr/workflows"), true), "\n";
echo Task\Sidebar::link("/inventory"), "\n";

Task\Route::workspace("");

// The folder a page names is the second segment of a /w/ path, and a path
// that is not one names none.
$_SERVER["REQUEST_URI"] = "/development/w/fx-wr/workflows/01HZ";
echo Task\WorkspaceNav::asked(), "\n";

$_SERVER["REQUEST_URI"] = "/development/settings";
echo "[", Task\WorkspaceNav::asked(), "]\n";
---
/development/w/fx-wr
/development/w/fx-wr/workflows
/development/w/fx-wr/workflows/new?x=1
/development/w/fx-wr?view=users
/development/settings
/development/f/malta
/workflows/01HZ / /settings
true false
/development/w/fx-wr/inventory
fx-wr
[]
