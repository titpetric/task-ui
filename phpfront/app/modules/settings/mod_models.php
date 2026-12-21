<?php

// @route GET /settings/models

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_models lists the named model endpoints, with the forms that add and
// change them behind add and edit.
//
// The page reads and does not write. Every form puts to the API, which gates
// the change again; the key is never read here, only whether one is set.
class mod_models implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "Model resources name an endpoint once and keep its key encrypted. An agent profile picks a harness and one of these resources for the user.";
	}

	/** RESOURCES is the heading of the resources block. */
	static function RESOURCES() {
		return "Model resources";
	}

	/** RESOURCES_NOTE is the faint note beside it. */
	static function RESOURCES_NOTE() {
		return "the endpoints and their keys";
	}

	/** NO_RESOURCES is what the resources block says with none. */
	static function NO_RESOURCES() {
		return "No model resources yet.";
	}

	/** NONE is what an empty endpoint field says. */
	static function NONE() {
		return "provider default";
	}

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

		$chrome->heading(Task\Setup::MODELS(), [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::MODELS(), "href" => ""],
		]);

		$store = new Task\Settings\Models($chrome->db);
		$resources = $store->resources();
		$keyed = $store->keyed();
		$edits = $chrome->allowed("integration/edit");
		$head = new Task\Head(Task\Setup::MODELS(), self::LEAD());
		$buttons = new Task\Buttons;
		$buttons->item("terminal", "Harnesses", ["href" => Task\Route::href("/settings/harnesses")]);
		$head->buttons($buttons->data());
		$view->page(["head" => $head->data(), "resources" => $this->resources($resources, $keyed, $edits)], "models.tpl");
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
				"title" => self::RESOURCES(),
				"note" => self::RESOURCES_NOTE(),
				"empty" => count($rows) === 0 ? self::NO_RESOURCES() : "",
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
			"provider" => self::label(Task\Settings\Models::resourceProviders(), $provider),
			"base_url" => $base,
			"base_label" => self::NONE(),
			"model" => $model,
			"model_label" => self::NONE(),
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
			"data-confirm" => "Delete the model resource " . $name . "? Its stored key is removed too; users that name it must choose another first.",
			"data-confirm-ok" => "Delete",
			"data-next" => "/settings/models?notice=Model+resource+deleted",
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
