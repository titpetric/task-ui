name: user-keys
description: A user's keys are the SSH keys of the user scope, and the dialogs that add one post to the user's endpoint.
---
<?php

$keys = [
	["name" => "user_ann_deploy", "purpose" => "ssh", "scope" => "user:u1", "workspace" => ""],
	["name" => "user_bob_deploy", "purpose" => "ssh", "scope" => "user:u2", "workspace" => ""],
	["name" => "space_w1", "purpose" => "ssh", "scope" => "workspace:w1", "workspace" => "w1"],
	["name" => "encrypt", "purpose" => "encrypt", "scope" => "user:u1", "workspace" => ""],
];

echo implode(",", array_column(Task\Key::ofUserScope($keys, "u1"), "name")), "\n";
echo implode(",", array_column(Task\Key::ofUserScope($keys, "u2"), "name")), "\n";
echo count(Task\Key::ofUserScope($keys, "u3")), "\n";

$dialog = Task\Key::userDialogs("u1", "ann", "/keys", "/users/ann/settings");
echo $dialog["generate"]["api"], "\n";
echo $dialog["upload"]["api"], "\n";
echo $dialog["generate"]["prefix"], " ", $dialog["generate"]["target"], "\n";
echo $dialog["upload"]["next"], "\n";
---
user_ann_deploy
user_bob_deploy
0
/api/users/u1/keys/generate
/api/users/u1/keys/upload
user_ann for ann
/users/ann/settings?notice=Key+uploaded
