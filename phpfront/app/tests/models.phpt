name: models
description: Model resource and combo reads, key presence, and internal secret scopes stay off the settings secrets list.
---
<?php

$store = new Task\Settings\Models;

foreach ($store->resources() as $resource) {
	echo $resource->getId(), " ", $resource->getName(), " ", $resource->getProvider(), " ", $resource->getDefaultResource() ? "default" : "-", "\n";
}

foreach ($store->combos() as $combo) {
	echo $combo->getId(), " ", $combo->getName(), " ", $combo->getHarness(), " ", $combo->getModelId(), " ", $combo->getDefaultCombo() ? "default" : "-", "\n";
}

$one = $store->resource("fx-models-r1");
$combo = $store->combo("fx-models-c1");
echo $one === null ? "missing" : $one->getName(), "\n";
echo $combo === null ? "missing" : $combo->getName(), "\n";
echo $store->resource("fx-models-nope") === null ? "no-resource" : "found", " ", $store->combo("fx-models-nope") === null ? "no-combo" : "found", "\n";

$keyed = $store->keyed();
echo isset($keyed["fx-models-r1"]) ? "r1-key" : "r1-no-key", " ", isset($keyed["fx-models-r2"]) ? "r2-key" : "r2-no-key", "\n";

$secrets = new Task\Settings\Secrets;
$names = [];
$bad = [];

foreach ($secrets->all() as $secret) {
	$names[] = $secret->getName();
}

foreach ($secrets->scopes() as $scope) {
	if (preg_match('/^(integration|user|agent|model):/', $scope) === 1) {
		$bad[] = $scope;
	}
}

echo in_array("MODEL_FIXTURE", $names, true) ? "workspace-present" : "workspace-missing", " ", count($bad), "\n";
echo $secrets->byId("fx-models-s-model") === null ? "model-hidden" : "model-leaked", " ", $secrets->byId("fx-models-s-agent") === null ? "agent-hidden" : "agent-leaked", "\n";
echo $secrets->byId("fx-models-s-ws") === null ? "ws-missing" : "ws-visible", " ", $secrets->count() === count($secrets->all()) ? "count-ok" : "count-diff", "\n";
echo Task\Agent::RESOURCE_PROVIDERS["openapi"], "\n";
$harnesses = Task\Agent::harnesses();
echo isset($harnesses["claude"]) ? "claude" : "no-claude", " ", isset($harnesses["opencode"]) ? "opencode" : "no-opencode", " ", isset($harnesses["pi"]) ? "pi" : "no-pi", " ", isset($harnesses["herdr"]) ? "herdr" : "no-herdr", "\n";
$storeH = new Task\Settings\Harnesses;
$claude = $storeH->row("claude");
echo implode(" ", json_decode($claude->getArgs(), true)), " ", implode(" ", json_decode($claude->getStartArgs(), true)), " ", implode(" ", json_decode($claude->getResumeArgs(), true)), "\n";
$agents = new Task\User\Agents;
echo count($agents->combos()), "\n";
echo Task\Notice::notice("Model resource added"), " [", Task\Notice::notice("<script>alert(1)</script>"), "] [", Task\Notice::error("not-a-notice"), "]\n";
---
fx-models-r2 fx-models-cloud openrouter -
fx-models-r1 fx-models-gpu openapi default
fx-models-c2 fx-models-cloud pi fx-models-r2 -
fx-models-c1 fx-models-qwen claude fx-models-r1 default
fx-models-gpu
fx-models-qwen
no-resource no-combo
r1-key r2-no-key
workspace-present 0
model-hidden agent-hidden
ws-visible count-ok
OpenAPI
claude opencode pi herdr
--dangerously-skip-permissions --session-id {session} --resume {session}
2
Model resource added [] []
