name: Runs render
description: The runs view swaps in place, names workspaces and not folders, and a selected bar links the page without its window.
---
<?php

require "ext/autoload.php";

require "modules/runs/mod_runs.php";

$module = new mod_runs;
$chrome = new Task\Chrome(Task\DB::reader());
$view = new Task\View($module, $chrome);

$chart = [
	"sum" => "1 run in 30 days",
	"failed" => "",
	"median" => "",
	"swap" => "#runs-view",
	"durations" => [],
	"charts" => [[
		"class" => "activity-chart",
		"title" => "Last 30 days",
		"label" => "Runs per day",
		"n" => "30",
		"stats" => ["text" => "", "title" => ""],
		"bars" => [[
			"class" => "tip tip-end selected",
			"href" => "/runs?workspace=fx",
			"current" => "true",
			"tip" => "1 run",
			"hit" => "",
			"ok" => "height:4%",
			"failed" => "",
			"other" => "",
		]],
		"lines" => [],
		"ticks" => [],
	]],
];
$html = $view->partial("components/chart.tpl", ["data_chart" => $chart]);

echo substr_count($html, "hx-select=\"#runs-view\""), " ", substr_count($html, "aria-current=\"true\""), " ", strpos($html, "selected") !== false ? "selected" : "bad", "\n";

$filters = new Task\Filters("/runs", "filters", "Filter");
$filters->htmx();
$filters->field(["name" => "workspace", "label" => "Workspace", "type" => "select", "id" => "runs-workspace", "empty" => "all workspaces", "options" => Task\Filters::choices(["alpha"], "")]);
$data = [
	"form" => ["workspace" => "", "job" => "", "state" => "", "user" => "", "n" => "15", "batch" => "", "from" => "", "to" => ""],
	"filters" => $filters->data(),
	"folders" => ["alpha"],
	"states" => [],
	"users" => [],
	"sizes" => ["15"],
	"activity" => [],
	"tooling" => [],
	"summarize" => false,
	"rows" => [],
	"pager" => Task\Pager::of("/runs", "", ""),
];
$html = $view->partial("view.tpl", ["data" => $data]);

echo substr_count($html, "id=\"runs-view\""), " ", strpos($html, "name=\"workspace\"") !== false ? "workspace" : "bad", " ", strpos($html, "hx-target=\"#runs-view\"") !== false ? "hx" : "bad", " ", strpos($html, ">Workspace<") !== false ? "label" : "bad", "\n";
---
1 1 selected
1 workspace hx label
