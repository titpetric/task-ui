name: role picker
description: The role picker offers admin, runner and viewer as one select, with the chosen one marked.
---
<?php

require "ext/autoload.php";

$field = Task\RolePicker::field("admin");

echo implode(",", array_column($field["options"], "value")), "\n";

foreach ($field["options"] as $option) {
	if ($option["selected"]) {
		echo $option["value"], " ", $option["label"], "\n";
	}
}

$tpl = new MiniTPL\Template(["theme/templates/"]);
$tpl->load("components/role-picker.tpl");
$tpl->assign("data_role", $field);
$html = $tpl->get();

echo var_export(strpos($html, '<option value="admin" selected>Admin</option>') !== false, true), " ", var_export(strpos($html, '<option value="runner">Runner</option>') !== false, true), " ", var_export(strpos($html, '<option value="viewer">Viewer</option>') !== false, true), "\n";
---
admin,runner,viewer
admin Admin
true true true
