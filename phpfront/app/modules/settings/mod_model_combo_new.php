<?php

// @route GET /settings/models/combos/new

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_model_combo_new is the form that pairs a harness with a model resource.
//
// The page reads and does not write. The form posts to /api/harness-models,
// which gates the change again.
class mod_model_combo_new implements Module {
	/** TITLE is the heading, the last crumb and what the browser tab says. */
	const TITLE = "Add combo";

	/** LEAD is the sentence under the heading. */
	const LEAD = "A harness paired with one model resource. An agent profile that names the combo gets both, and the resource supplies the endpoint and key.";

	/** NEXT is where the script goes once the combo is added. */
	const NEXT = "/settings/models?notice=Combo+added";

	/** SUBMIT is what the button of the form says. */
	const SUBMIT = "Add combo";

	/** NO_RESOURCE is what the page says before any model resource exists. */
	const NO_RESOURCE = "No model resource yet. Add one before adding a combo.";

	/** HARNESS is the harness the form opens on. */
	const HARNESS = "claude";

	function name() {
		return "settings";
	}

	function title() {
		return "Settings";
	}

	function icon() {
		return "settings";
	}

	function serve() {
		$chrome = new Task\Chrome;
		$view = new Task\View($this, $chrome);

		if (!$chrome->allowed("integration/edit")) {
			$view->refused();

			return;
		}

		$store = new Task\Settings\Models($chrome->db);
		$resources = $store->resources();

		if (count($resources) === 0) {
			$view->missing(self::NO_RESOURCE);

			return;
		}

		$chrome->heading(self::TITLE, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::MODELS, "href" => "/settings/models"],
			["text" => self::TITLE, "href" => ""],
		]);

		$head = new Task\Head(self::TITLE, self::LEAD);
		$steps = Task\Setup::steps($chrome, Task\Setup::MODELS);
		$view->page([
			"head" => $head->data(),
			"action" => "/api/harness-models",
			"method" => "POST",
			"name" => "",
			"harnesses" => Task\Agent::choices(Task\Agent::harnesses($chrome->db), self::HARNESS),
			"models" => self::models($resources, ""),
			"model_id" => "",
			"default_combo" => false,
			"submit" => self::SUBMIT,
			"next" => self::NEXT,
			"cancel" => Task\Route::href("/settings/models"),
			"trail" => Task\Setup::trail($steps),
		], "model_combo_form.tpl");
	}

	/** models is the model resources as select options, the chosen one marked. */
	static function models($resources, $chosen) {
		$out = [];

		foreach ($resources as $resource) {
			$provider = isset(Task\Agent::RESOURCE_PROVIDERS[$resource->getProvider()]) ? Task\Agent::RESOURCE_PROVIDERS[$resource->getProvider()] : $resource->getProvider();
			$model = $resource->getModel();
			$out[] = [
				"value" => $resource->getId(),
				"label" => $resource->getName() . " (" . $provider . ($model === "" ? "" : ", " . $model) . ")",
				"selected" => $resource->getId() === $chosen,
			];
		}

		return $out;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_model_combo_new;
	$mod->serve();
}
