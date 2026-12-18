<?php

// @route GET /settings/models/combos/{id}

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_model_combo_edit is the form that changes a harness and model resource
// pair.
//
// The page reads and does not write. The form puts to /api/harness-models,
// which gates the change again.
class mod_model_combo_edit implements Module {
	/** LEAD is the sentence under the heading. */
	const LEAD = "A harness paired with one model resource. An agent profile that names the combo gets both, and the resource supplies the endpoint and key.";

	/** NEXT is where the script goes once the combo is saved. */
	const NEXT = "/settings/models?notice=Combo+saved";

	/** SUBMIT is what the button of the form says. */
	const SUBMIT = "Save";

	/** MISSING is what an ID that names no combo answers. */
	const MISSING = "No combo with that ID.";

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
		$row = $store->combo(Task\Route::param("id"));

		if ($row === null) {
			$view->missing(self::MISSING);

			return;
		}

		$name = $row->getName();
		$title = "Edit " . $name;
		$resources = $store->resources();
		$chrome->heading($title, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::MODELS, "href" => "/settings/models"],
			["text" => $name, "href" => ""],
		]);

		$head = new Task\Head($title, self::LEAD);
		$steps = Task\Setup::steps($chrome, Task\Setup::MODELS);
		$view->page([
			"head" => $head->data(),
			"action" => "/api/harness-models/" . Task\Route::pathEscape($row->getId()),
			"method" => "PUT",
			"name" => $name,
			"harnesses" => Task\Agent::choices(Task\Agent::harnesses($chrome->db), $row->getHarness()),
			"models" => self::models($resources, $row->getModelId()),
			"model_id" => $row->getModelId(),
			"default_combo" => $row->getDefaultCombo(),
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
	$mod = new mod_model_combo_edit;
	$mod->serve();
}
