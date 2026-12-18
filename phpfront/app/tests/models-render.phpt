name: models render
description: The models list and its forms draw the picker, rows and add actions from the model and combo data.
---
<?php

require "ext/autoload.php";
require "modules/settings/mod_models.php";
require "modules/settings/mod_model_combo_new.php";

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
$combos = $store->combos();
$byId = [];

foreach ($resources as $resource) {
	$byId[$resource->getId()] = $resource;
}

$mod = new mod_models;
$head = new Task\Head(Task\Setup::MODELS, "Lead");
$html = render("models.tpl", [
	"head" => $head->data(),
	"resources" => $mod->resources($resources, $store->keyed(), true),
	"combos" => $mod->combos($combos, $byId, true),
	"trail" => [],
]);

echo var_export(strpos($html, "fx-models-gpu") !== false, true), " ", var_export(strpos($html, "fx-models-qwen") !== false, true), " ", var_export(strpos($html, "Add resource") !== false, true), " ", var_export(strpos($html, "Add combo") !== false, true), "\n";
echo var_export(strpos($html, 'href="/settings/models/resources/fx-models-r1"') !== false, true), " ", var_export(strpos($html, 'data-delete="/api/model-resources/fx-models-r1"') !== false, true), "\n";

$head = new Task\Head("Add model resource", "Lead");
$form = render("model_resource_form.tpl", [
	"head" => $head->data(),
	"id" => "",
	"action" => "/api/model-resources",
	"method" => "POST",
	"name" => "",
	"providers" => Task\Agent::choices(Task\Agent::RESOURCE_PROVIDERS, "openrouter"),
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
	"providers" => Task\Agent::choices(Task\Agent::RESOURCE_PROVIDERS, "openapi"),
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

$combo = render("model_combo_form.tpl", [
	"head" => $head->data(),
	"action" => "/api/harness-models",
	"method" => "POST",
	"name" => "",
	"harnesses" => Task\Agent::choices(Task\Agent::HARNESSES, "claude"),
	"models" => mod_model_combo_new::models($resources, ""),
	"model_id" => "",
	"default_combo" => false,
	"submit" => "Add combo",
	"next" => "/settings/models?notice=Combo+added",
	"cancel" => "/settings/models",
	"trail" => [],
]);

echo var_export(strpos($combo, "Choose a model resource") !== false, true), " ", var_export(strpos($combo, "fx-models-gpu (OpenAPI, qwen3-coder)") !== false, true), "\n";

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
true true true true
true true
true true true true true
true true true
true true
true true
