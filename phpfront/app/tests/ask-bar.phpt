name: ask bar
description: >
  The fragment the header's input swaps in carries each hit's path and first
  line, escapes the chunk, links to the full answer, and stays empty for an
  empty question; the header draws the input only with a workspace.
---
<?php

require "ext/autoload.php";

require "modules/ask/mod_ask.php";

$hits = [
	["path" => "docs/deploy.md", "line" => 12, "ingested_at" => "2026-12-05T14:44:00Z", "text" => "Deploy a workspace with task-ui deploy.\nSecond line."],
];
$module = new mod_ask;
$chrome = new Task\Chrome(Task\DB::reader());
$view = new Task\View($module, $chrome);
$data = mod_ask::fragment("fx-wp-alpha", "deploy workspace", $hits, "none");
$html = $view->partial("ask_results.tpl", ["data" => $data]);

echo strpos($html, "docs/deploy.md:12") !== false ? "path" : "bad", " ";
echo strpos($html, "Deploy a workspace with task-ui deploy.") !== false ? "snippet" : "bad", " ";
echo strpos($html, "Second line.") === false ? "one-line" : "leak", "\n";
echo strpos($html, "All results") !== false ? "all" : "bad", " ";
echo strpos($html, "q=deploy+workspace") !== false ? "query" : "bad", "\n";

// A chunk is escaped: the fragment is markup the page did not build.
$bad = mod_ask::fragment("fx-wp-alpha", "x", [["path" => "a", "line" => 1, "text" => "<script>alert(1)</script>"]], "");
$html = $view->partial("ask_results.tpl", ["data" => $bad]);

echo strpos($html, "<script>") === false && strpos($html, "&lt;script&gt;") !== false ? "escaped" : "bad", "\n";

// An empty question says nothing, and a question with no hit says that.
$empty = mod_ask::fragment("fx-wp-alpha", "", [], "");
$out = $view->partial("ask_results.tpl", ["data" => $empty]);
echo "empty=", trim($out) != "" ? "bad" : "ok", " ";

$none = mod_ask::fragment("fx-wp-alpha", "zzz", [], mod_ask::NONE);
echo strpos($view->partial("ask_results.tpl", ["data" => $none]), "supports that question") !== false ? "none" : "bad", "\n";

// The header draws the input on a workspace page and nothing on the index.
$here = ["base" => "", "workspace" => "fx-wp-alpha", "can" => ["workspace/view" => true]];
$html = $view->partial("components/askbar.tpl", ["data" => $here]);

echo strpos($html, "askbar-input") !== false && strpos($html, "hx-get=\"/w/fx-wp-alpha/ask\"") !== false ? "header" : "bad", " ";

$here["workspace"] = "";
echo trim($view->partial("components/askbar.tpl", ["data" => $here])) === "" ? "index" : "leak", "\n";
---
path snippet one-line
all query
escaped
empty=ok none
header index
