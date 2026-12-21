name: header picker
description: >
  The header workspace picker links a selected workspace name to its dashboard,
  keeps the switch arrow separate from that link, shows the count with no
  workspace link on the index, draws no project or folder counts, and leaves
  workspace views in the sidebar.
---
<?php

Task\Host::$base = "";
Task\Host::$whoami = "fx-wp-ann";
Task\Host::$folders = [
	Task\Fixture::folder("fx-wp-alpha/one"),
	Task\Fixture::folder("fx-wp-alpha/one/inner"),
	Task\Fixture::folder("fx-wp-alpha/two"),
	Task\Fixture::folder("fx-wp-beta/tool"),
];

$_SERVER["REQUEST_URI"] = "/";

$chrome = new Task\Chrome;
$picker = $chrome->spaces();

$tpl = new MiniTPL\Template(["theme/templates/"]);
$tpl->load("components/header-workspace-picker.tpl");
$tpl->assign("base", "");
$tpl->assign("data", $picker);
$html = $tpl->get();

echo strpos($html, "workspace-pick-none") !== false ? "none" : "bad", " ";
echo strpos($html, "2 workspaces") !== false ? "count" : "bad", " ";
echo strpos($html, "workspace-pick-meta") === false ? "no-meta" : "leak", " ";
echo strpos($html, "workspace-home") === false ? "no-link" : "leak", " ";
echo strpos($html, 'class="workspace-switch') !== false && strpos($html, "workspace-toggle") !== false ? "switch" : "bad", " ";
preg_match('/<summary[^>]*>(.*?)<\/summary>/s', $html, $noneSummary);
echo strpos($noneSummary[1] ?? "", "2 workspaces") !== false && strpos($noneSummary[1] ?? "", "workspace-chev") !== false ? "whole" : "bad", " ";
echo substr_count($html, 'role="menuitem"') === 2 ? "options" : "bad", "\n";

// A page in a workspace links its name to the workspace dashboard.
$chrome->at("fx-wp-alpha/one/inner");
$picker = $chrome->spaces();

$tpl = new MiniTPL\Template(["theme/templates/"]);
$tpl->load("components/header-workspace-picker.tpl");
$tpl->assign("base", "");
$tpl->assign("data", $picker);
$html = $tpl->get();

echo strpos($html, 'class="workspace-pick workspace-home" href="/w/fx-wp-alpha"') !== false ? "home" : "bad", " ";
preg_match('/<a[^>]*class="workspace-pick workspace-home"[^>]*>(.*?)<\/a>/s', $html, $homeLink);
echo strpos($homeLink[1] ?? "", "<i ") === false ? "plain" : "icon", " ";

preg_match('/<summary[^>]*>(.*?)<\/summary>/s', $html, $summary);
echo strpos($summary[1] ?? "", "<a ") === false ? "arrow-only" : "nested-link", " ";
echo strpos($summary[1] ?? "", "workspace-chev") !== false ? "arrow" : "bad", "\n";

// The workspace's own views stay in the sidebar.
$tpl = new MiniTPL\Template(["theme/templates/"]);
$tpl->load("components/sidebar-workspace-views.tpl");
$tpl->assign("base", "");
$tpl->assign("data", $picker);
$tpl->assign("chrome", $chrome->data());
$html = $tpl->get();

echo strpos($html, "workspace-views") !== false && strpos($html, "/w/fx-wp-alpha/artifacts") !== false ? "views" : "bad", "\n";
---
none count no-meta no-link switch whole options
home plain arrow-only arrow
views
