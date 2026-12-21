<?php

// @route GET /settings/models/resources/new
// @route GET /settings/models/resources/{id}

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_model_resource is the form that adds or changes a named model endpoint
// and its API key.
//
// The key is never read here: the page says whether one is set, and an empty
// field keeps it. The form posts to the API, which gates the change again.
class mod_model_resource implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "A named endpoint and the model it serves. Its API key is encrypted with the instance key and never shown again; an empty field keeps the current key.";
	}

	/** MISSING is what an ID that names no resource answers. */
	static function MISSING() {
		return "No model resource with that ID.";
	}

	/** HINT is what the key field says on a resource that has none. */
	static function HINT() {
		return "optional for local endpoints";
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

		$id = Task\Route::param("id");
		$editing = $id !== "";
		$row = null;
		$hasKey = false;

		if ($editing) {
			$store = new Task\Settings\Models($chrome->db);
			$row = $store->resource($id);

			if ($row === null) {
				$view->missing(self::MISSING());

				return;
			}

			$keyed = $store->keyed();
			$hasKey = isset($keyed[$row->getId()]);
		}

		$name = $row === null ? "" : $row->getName();
		$title = $editing ? "Edit " . $name : "Add model resource";
		$chrome->heading($title, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::MODELS(), "href" => "/settings/models"],
			["text" => $editing ? $name : $title, "href" => ""],
		]);

		$head = new Task\Head($title, self::LEAD());
		$view->page([
			"head" => $head->data(),
			"id" => $editing ? $row->getId() : "",
			"action" => $editing ? "/api/model-resources/" . Task\Route::pathEscape($row->getId()) : "/api/model-resources",
			"method" => $editing ? "PUT" : "POST",
			"name" => $name,
			"providers" => Task\Agent::choices(Task\Settings\Models::resourceProviders(), $row === null ? "openai" : $row->getProvider()),
			"base_url" => $row === null ? "" : $row->getBaseUrl(),
			"model" => $row === null ? "" : $row->getModel(),
			"default_resource" => $row !== null && $row->getDefaultResource(),
			"has_key" => $hasKey,
			"key_hint" => $hasKey ? "leave empty to keep the current key" : self::HINT(),
			"key_placeholder" => $hasKey ? "unchanged" : "",
			"submit" => $editing ? "Save" : "Add resource",
			"next" => $editing ? "/settings/models?notice=Model+resource+saved" : "/settings/models?notice=Model+resource+added",
			"cancel" => Task\Route::href("/settings/models"),
		], "model_resource_form.tpl");
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_model_resource;
	$mod->serve();
}
