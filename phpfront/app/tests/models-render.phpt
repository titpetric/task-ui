name: models render
description: The models list and its forms draw the picker, rows and add actions from the model resource data.
---
<?php

require "ext/autoload.php";
require "modules/settings/mod_models.php";

function render($template, $data) {
	$paths = ["modules/settings/templates/", "theme/templates/"];
	$tpl = new MiniTPL\Template($paths);
	$tpl->load($template);
	$tpl->assign("base", "");
	$tpl->assign("chrome", []);
	$tpl->assign("data", $data);

	return $tpl->get();
}

$store = new Task\Settings\Models;
$resources = $store->resources();

$mod = new mod_models;
$head = new Task\Head(Task\Setup::MODELS(), "Lead");
$html = render("models.tpl", [
	"head" => $head->data(),
	"resources" => $mod->resources($resources, $store->keyed(), true),
	"trail" => [],
]);

echo var_export(strpos($html, "fx-models-gpu") !== false, true), " ", var_export(strpos($html, "fx-models-cloud") !== false, true), " ", var_export(strpos($html, "Add resource") !== false, true), "\n";
echo var_export(strpos($html, 'href="/settings/models/resources/fx-models-r1"') !== false, true), " ", var_export(strpos($html, 'data-delete="/api/model-resources/fx-models-r1"') !== false, true), "\n";

$head = new Task\Head("Add model resource", "Lead");
$form = render("model_resource_form.tpl", [
	"head" => $head->data(),
	"id" => "",
	"action" => "/api/model-resources",
	"method" => "POST",
	"name" => "",
	"providers" => Task\Agent::choices(Task\Settings\Models::resourceProviders(), "openrouter"),
	"base_url" => "",
	"model" => "",
	"default_resource" => false,
	"has_key" => false,
	"key_hint" => "optional",
	"key_placeholder" => "",
	"submit" => "Add resource",
	"next" => "/settings/models?notice=Model+resource+added",
	"cancel" => "/settings/models",
	"trail" => [],
]);

echo var_export(strpos($form, "data-model-picker") !== false, true), " ", var_export(strpos($form, 'data-probe="/api/model-resources/probe"') !== false, true), " ", var_export(strpos($form, 'list="mr-models"') !== false, true), " ", var_export(strpos($form, 'value="openrouter" selected') !== false, true), " ", var_export(strpos($form, "clear_key") === false, true), "\n";

$edit = render("model_resource_form.tpl", [
	"head" => $head->data(),
	"id" => "fx-models-r1",
	"action" => "/api/model-resources/fx-models-r1",
	"method" => "PUT",
	"name" => "fx-models-gpu",
	"providers" => Task\Agent::choices(Task\Settings\Models::resourceProviders(), "openapi"),
	"base_url" => "http://gpu:8080/v1",
	"model" => "qwen3-coder",
	"default_resource" => true,
	"has_key" => true,
	"key_hint" => "kept",
	"key_placeholder" => "unchanged",
	"submit" => "Save",
	"next" => "/settings/models?notice=Model+resource+saved",
	"cancel" => "/settings/models",
	"trail" => [],
]);

echo var_export(strpos($edit, 'data-id="fx-models-r1"') !== false, true), " ", var_export(strpos($edit, "clear_key") !== false, true), " ", var_export(strpos($edit, 'value="qwen3-coder"') !== false, true), "\n";

$harness = render("harness_form.tpl", [
	"head" => $head->data(),
	"editing" => false,
	"action" => "/api/harnesses",
	"method" => "POST",
	"id" => "",
	"name" => "",
	"command" => "",
	"args" => "",
	"start_args" => "",
	"resume_args" => "",
	"install" => "",
	"description" => "",
	"submit" => "Add harness",
	"next" => "/settings/harnesses?notice=Harness+added",
	"cancel" => "/settings/harnesses",
]);
echo var_export(strpos($harness, 'name="start_args"') !== false, true), " ", var_export(strpos($harness, 'name="resume_args"') !== false, true), "\n";
---
true true true
true true
true true true true true
true true true
true true
