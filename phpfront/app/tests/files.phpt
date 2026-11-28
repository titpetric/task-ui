name: files
description: A checkout file's extension decides whether its row offers the editor.
---
<?php

foreach (["docs/api.md", "Makefile", "README", "tool.go", "logo.png", "archive.tgz"] as $name) {
	echo $name, " ", var_export(Task\Files::editable($name), true), "\n";
}
---
docs/api.md true
Makefile true
README true
tool.go true
logo.png false
archive.tgz false
