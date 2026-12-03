name: user-settings
description: Task\Settings\UserSettings reads and writes one user's own values, a value by name, and leaves another user's alone.
---
<?php

$settings = new Task\Settings\UserSettings;
$one = "fx-us-" . bin2hex(random_bytes(6));
$two = "fx-us-" . bin2hex(random_bytes(6));

echo json_encode($settings->values($one)), "\n";
echo $settings->get($one, "workspace", "fallback"), "\n";

$settings->set($one, "workspace", "malta");
$settings->set($one, "default_agent", "claude");
$settings->set($one, "workspace", "internal");
$settings->remember($two, "blog");

echo json_encode($settings->values($one)), "\n";
echo $settings->get($one, "workspace"), "\n";
echo json_encode($settings->values($two)), "\n";

var_export($settings->set("", "workspace", "x"));
echo "\n";
---
[]
fallback
{"default_agent":"claude","workspace":"internal"}
internal
{"workspace":"blog"}
false
