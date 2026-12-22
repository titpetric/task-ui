name: files
description: A checkout file's extension decides whether its row offers the editor.
---
<?php

foreach (["docs/api.md", "Makefile", "README", "tool.go", "logo.png", "archive.tgz"] as $name) {
	echo $name, " ", var_export(Task\Files::editable($name), true), "\n";
}

// A workspace's home is a Files panel with the same write controls as a project's.
$entries = [
	["name" => "docs", "dir" => true, "size" => 0, "mod_time" => "", "path" => "docs", "folder" => "", "sealed" => false, "exec" => false],
	["name" => "notes.md", "dir" => false, "size" => 12, "mod_time" => "", "path" => "notes.md", "folder" => "", "sealed" => false, "exec" => false],
];
$home = Task\Files::home($entries, "malta/agent-data", ["malta"], true);

echo count($home["rows"]), " ", count($home["buttons"]["items"]), " ", $home["buttons"]["items"][0]["label"], "\n";
echo $home["rows"][0]["menu"]["empty"] ? "no-menu" : "menu", " ", $home["rows"][1]["editable"] ? "editable" : "plain", "\n";
---
docs/api.md true
Makefile true
README true
tool.go true
logo.png false
archive.tgz false
2 3 Upload
menu editable
