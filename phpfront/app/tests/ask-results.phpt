name: ask results
description: >
  The fragment a live Ask request returns carries each source's file and first
  line, escapes the text, links to the full answer, and stays empty for an
  empty question.
---
<?php

require "ext/autoload.php";

require "modules/ask/mod_ask.php";

$hits = [
	["rel" => "README.md", "lines" => "12", "text" => "Deploy a workspace with task-ui deploy.\nSecond line."],
];
$module = new mod_ask;
$chrome = new Task\Chrome(Task\DB::reader());
$view = new Task\View($module, $chrome);
$data = mod_ask::fragment("fx-wp-alpha", "deploy workspace", $hits, "none");
$html = $view->partial("ask_results.tpl", ["data" => $data]);

echo strpos($html, "README.md:12") !== false ? "path" : "bad", " ";
echo strpos($html, "Deploy a workspace with task-ui deploy.") !== false ? "snippet" : "bad", " ";
echo strpos($html, "Second line.") === false ? "one-line" : "leak", "\n";
echo strpos($html, "All results") !== false ? "all" : "bad", " ";
echo strpos($html, "q=deploy+workspace") !== false ? "query" : "bad", "\n";

// A source is escaped: the fragment is markup the page did not build.
$bad = mod_ask::fragment("fx-wp-alpha", "x", [["rel" => "a", "lines" => "1", "text" => "<script>alert(1)</script>"]], "");
$html = $view->partial("ask_results.tpl", ["data" => $bad]);

echo strpos($html, "<script>") === false && strpos($html, "&lt;script&gt;") !== false ? "escaped" : "bad", "\n";

// An empty question says nothing, and a question with no source says that.
$empty = mod_ask::fragment("fx-wp-alpha", "", [], "");
$out = $view->partial("ask_results.tpl", ["data" => $empty]);
echo "empty=", trim($out) != "" ? "bad" : "ok", " ";

$none = mod_ask::fragment("fx-wp-alpha", "zzz", [], mod_ask::NONE());
echo strpos($view->partial("ask_results.tpl", ["data" => $none]), "supports that question") !== false ? "none" : "bad", "\n";
---
path snippet one-line
all query
escaped
empty=ok none
