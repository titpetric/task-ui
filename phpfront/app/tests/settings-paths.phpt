name: settings-paths
description: A workspace's settings, its secrets and a project's page live under the workspace, and a project at the root under internal.
---
<?php

Task\Host::$base = "/development";
$named = ["fx-sp", "fx-sp-b"];

echo Task\Project::path("fx-sp/apps", $named), "\n";
echo Task\Project::path("tool", $named), "\n";
echo Task\Project::newHref("fx-sp"), "\n";
echo Task\Workspace::secretsHref("fx-sp"), "\n";
echo Task\Workspace::keysHref("fx-sp"), "\n";
echo Task\Project::crumbs("fx-sp/apps", $named, "Edit")[0]["href"], "\n";
---
/w/fx-sp/settings/projects/apps
/settings/workspaces/projects/tool
/development/w/fx-sp/settings/projects/new
/development/w/fx-sp/settings/secrets
/development/w/fx-sp/settings#keys
/w/fx-sp/settings/projects
