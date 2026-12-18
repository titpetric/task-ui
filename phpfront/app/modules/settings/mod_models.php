<?php

// @route GET /settings/models

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_models lists the named model endpoints and the harness and model
// resource pairs, with the forms that add and change them behind add and edit.
//
// The page reads and does not write. Every form puts to the API, which gates
// the change again; the key is never read here, only whether one is set.
class mod_models implements Module {
	/** LEAD is the sentence under the heading. */
	const LEAD = "Model resources name an endpoint once and keep its key encrypted. A combo pairs a harness with a resource; an agent profile that names the combo gets both.";

	/** RESOURCES is the heading of the resources block. */
	const RESOURCES = "Model resources";

	/** RESOURCES_NOTE is the faint note beside it. */
	const RESOURCES_NOTE = "the endpoints and their keys";

	/** COMBOS is the heading of the combos block. */
	const COMBOS = "Harness and model combos";

	/** COMBOS_NOTE is the faint note beside it. */
	const COMBOS_NOTE = "a harness paired with a resource";

	/** NO_RESOURCES is what the resources block says with none. */
	const NO_RESOURCES = "No model resources yet.";

	/** NO_COMBOS is what the combos block says with none. */
	const NO_COMBOS = "No combos yet.";

	/** NEED_RESOURCE is why Add combo is off before a resource exists. */
	const NEED_RESOURCE = "Add a model resource first";

	/** NONE is what an empty endpoint field says. */
	const NONE = "provider default";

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

		if (!$chrome->allowed("integration/view")) {
			$view->refused();

			return;
		}

		$chrome->heading(Task\Setup::MODELS, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::MODELS, "href" => ""],
		]);

		$store = new Task\Settings\Models($chrome->db);
		$resources = $store->resources();
		$combos = $store->combos();
		$keyed = $store->keyed();
		$byId = [];

		foreach ($resources as $resource) {
			$byId[$resource->getId()] = $resource;
		}

		$edits = $chrome->allowed("integration/edit");
		$steps = Task\Setup::steps($chrome, Task\Setup::MODELS);
		$head = new Task\Head(Task\Setup::MODELS, self::LEAD);
		$buttons = new Task\Buttons;
		$buttons->item("terminal", "Harnesses", ["href" => Task\Route::href("/settings/harnesses")]);
		$head->buttons($buttons->data());
		$view->page([
			"head" => $head->data(),
			"resources" => $this->resources($resources, $keyed, $edits),
			"combos" => $this->combos($combos, $byId, $edits, Task\Agent::harnesses($chrome->db)),
			"trail" => Task\Setup::trail($steps),
		], "models.tpl");
	}

	/** resources is the resources block and its rows. */
	function resources($resources, $keyed, $edits) {
		$buttons = new Task\Buttons(true);

		if ($edits) {
			$buttons->primary("plus", "Add resource", ["href" => Task\Route::href("/settings/models/resources/new")]);
		}

		$rows = [];

		foreach ($resources as $resource) {
			$rows[] = $this->resourceRow($resource, $keyed, $edits);
		}

		return [
			"block" => [
				"title" => self::RESOURCES,
				"note" => self::RESOURCES_NOTE,
				"empty" => count($rows) === 0 ? self::NO_RESOURCES : "",
				"buttons" => $buttons->data(),
			],
			"rows" => $rows,
		];
	}

	/** resourceRow is one model resource as the table draws it. */
	function resourceRow($resource, $keyed, $edits) {
		$id = $resource->getId();
		$name = $resource->getName();
		$provider = $resource->getProvider();
		$base = $resource->getBaseUrl();
		$model = $resource->getModel();
		$hasKey = isset($keyed[$id]);

		return [
			"name" => $name,
			"href" => $edits ? Task\Route::href("/settings/models/resources/" . Task\Route::pathEscape($id)) : "",
			"default" => $resource->getDefaultResource(),
			"provider" => self::label(Task\Agent::RESOURCE_PROVIDERS, $provider),
			"base_url" => $base,
			"base_label" => self::NONE,
			"model" => $model,
			"model_label" => self::NONE,
			"has_key" => $hasKey,
			"menu" => $this->resourceMenu($id, $name, $edits)->data(),
		];
	}

	/** resourceMenu is the actions on one model resource. */
	function resourceMenu($id, $name, $edits) {
		$menu = new Task\Menu("Actions on " . $name);
		$menu->when($edits, "edit", "Edit", [
			"href" => Task\Route::href("/settings/models/resources/" . Task\Route::pathEscape($id)),
		]);
		$menu->whenDanger($edits, "trash", "Delete", [
			"data-delete" => "/api/model-resources/" . Task\Route::pathEscape($id),
			"data-confirm" => "Delete the model resource " . $name . "? Its stored key is removed too; combos that name it must be removed first.",
			"data-confirm-ok" => "Delete",
			"data-next" => "/settings/models?notice=Model+resource+deleted",
		]);

		return $menu;
	}

	/** combos is the combos block and its rows. */
	function combos($combos, $byId, $edits, $harnesses) {
		$buttons = new Task\Buttons(true);

		if ($edits && count($byId) > 0) {
			$buttons->primary("plus", "Add combo", ["href" => Task\Route::href("/settings/models/combos/new")]);
		} elseif ($edits) {
			$buttons->item("plus", "Add combo", ["disabled" => self::NEED_RESOURCE]);
		}

		$rows = [];

		foreach ($combos as $combo) {
			$rows[] = $this->comboRow($combo, $byId, $edits, $harnesses);
		}

		return [
			"block" => [
				"title" => self::COMBOS,
				"note" => self::COMBOS_NOTE,
				"empty" => count($rows) === 0 ? self::NO_COMBOS : "",
				"buttons" => $buttons->data(),
			],
			"rows" => $rows,
		];
	}

	/** comboRow is one combo and the resource it names. */
	function comboRow($combo, $byId, $edits, $harnesses) {
		$id = $combo->getId();
		$name = $combo->getName();
		$harness = $combo->getHarness();
		$modelID = $combo->getModelId();
		$resource = isset($byId[$modelID]) ? $byId[$modelID] : null;
		$resourceName = "";
		$resourceHref = "";
		$provider = "";
		$model = "";
		$base = "";

		if ($resource !== null) {
			$resourceName = $resource->getName();
			$resourceHref = $edits ? Task\Route::href("/settings/models/resources/" . Task\Route::pathEscape($resource->getId())) : "";
			$provider = self::label(Task\Agent::RESOURCE_PROVIDERS, $resource->getProvider());
			$model = $resource->getModel();
			$base = $resource->getBaseUrl();
		}

		return [
			"name" => $name,
			"href" => $edits ? Task\Route::href("/settings/models/combos/" . Task\Route::pathEscape($id)) : "",
			"default" => $combo->getDefaultCombo(),
			"harness" => self::label($harnesses, $harness),
			"resource" => $resourceName === "" ? ($modelID === "" ? "none" : "missing resource") : $resourceName,
			"resourceHref" => $resourceHref,
			"provider" => $provider,
			"model" => $model,
			"base_url" => $base,
			"menu" => $this->comboMenu($id, $name, $edits)->data(),
		];
	}

	/** comboMenu is the actions on one combo. */
	function comboMenu($id, $name, $edits) {
		$menu = new Task\Menu("Actions on " . $name);
		$menu->when($edits, "edit", "Edit", ["href" => Task\Route::href("/settings/models/combos/" . Task\Route::pathEscape($id))]);
		$menu->whenDanger($edits, "trash", "Delete", [
			"data-delete" => "/api/harness-models/" . Task\Route::pathEscape($id),
			"data-confirm" => "Delete the combo " . $name . "? Agent profiles that name it must choose another first.",
			"data-confirm-ok" => "Delete",
			"data-next" => "/settings/models?notice=Combo+deleted",
		]);

		return $menu;
	}

	/** label is the name a map gives a value, or the value where it names none. */
	static function label($map, $value) {
		return isset($map[$value]) ? $map[$value] : $value;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_models;
	$mod->serve();
}
