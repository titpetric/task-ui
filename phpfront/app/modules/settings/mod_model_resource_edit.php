<?php

// @route GET /settings/models/resources/{id}

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_model_resource_edit is the form that changes a model resource, its
// endpoint, its default flag and its key.
//
// The key is never read here: the page says whether one is set, and an empty
// field keeps it. The form puts to the API, which gates the change again.
class mod_model_resource_edit implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "A named endpoint and the model it serves. Its API key is encrypted with the instance key and never shown again; an empty field keeps the current key.";
	}

	/** NEXT is where the script goes once the resource is saved. */
	static function NEXT() {
		return "/settings/models?notice=Model+resource+saved";
	}

	/** SUBMIT is what the button of the form says. */
	static function SUBMIT() {
		return "Save";
	}

	/** KEEPS is what the key field says where a key is stored. */
	static function KEEPS() {
		return "leave empty to keep the current key";
	}

	/** HINT is what it says where none is stored. */
	static function HINT() {
		return "optional for local endpoints";
	}

	/** MISSING is what an ID that names no resource answers. */
	static function MISSING() {
		return "No model resource with that ID.";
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

		if (!$chrome->allowed("integration/edit")) {
			$view->refused();

			return;
		}

		$store = new Task\Settings\Models($chrome->db);
		$row = $store->resource(Task\Route::param("id"));

		if ($row === null) {
			$view->missing(self::MISSING());

			return;
		}

		$name = $row->getName();
		$title = "Edit " . $name;
		$keyed = $store->keyed();
		$hasKey = isset($keyed[$row->getId()]);
		$chrome->heading($title, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::MODELS(), "href" => "/settings/models"],
			["text" => $name, "href" => ""],
		]);

		$head = new Task\Head($title, self::LEAD());
		$view->page([
			"head" => $head->data(),
			"id" => $row->getId(),
			"action" => "/api/model-resources/" . Task\Route::pathEscape($row->getId()),
			"method" => "PUT",
			"name" => $name,
			"providers" => Task\Agent::choices(Task\Settings\Models::resourceProviders(), $row->getProvider()),
			"base_url" => $row->getBaseUrl(),
			"model" => $row->getModel(),
			"default_resource" => $row->getDefaultResource(),
			"has_key" => $hasKey,
			"key_hint" => $hasKey ? self::KEEPS() : self::HINT(),
			"key_placeholder" => $hasKey ? "unchanged" : "",
			"submit" => self::SUBMIT(),
			"next" => self::NEXT(),
			"cancel" => Task\Route::href("/settings/models"),
		], "model_resource_form.tpl");
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_model_resource_edit;
	$mod->serve();
}
