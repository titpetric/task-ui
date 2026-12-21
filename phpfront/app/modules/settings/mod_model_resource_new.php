<?php

// @route GET /settings/models/resources/new

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_model_resource_new is the form that adds a named model endpoint and its
// API key.
//
// The page reads and does not write. The form posts to /api/model-resources,
// which gates it again and encrypts the key.
class mod_model_resource_new implements Module {
	/** TITLE is the heading, the last crumb and what the browser tab says. */
	static function TITLE() {
		return "Add model resource";
	}

	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "A named endpoint and the model it serves. Its API key is encrypted with the instance key and never shown again.";
	}

	/** NEXT is where the script goes once the resource is added. */
	static function NEXT() {
		return "/settings/models?notice=Model+resource+added";
	}

	/** SUBMIT is what the button of the form says. */
	static function SUBMIT() {
		return "Add resource";
	}

	/** PROVIDER is the provider the form opens on. */
	static function PROVIDER() {
		return "openai";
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

		$chrome->heading(self::TITLE(), [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::MODELS(), "href" => "/settings/models"],
			["text" => self::TITLE(), "href" => ""],
		]);

		$head = new Task\Head(self::TITLE(), self::LEAD());
		$view->page([
			"head" => $head->data(),
			"id" => "",
			"action" => "/api/model-resources",
			"method" => "POST",
			"name" => "",
			"providers" => Task\Agent::choices(Task\Settings\Models::resourceProviders(), self::PROVIDER()),
			"base_url" => "",
			"model" => "",
			"default_resource" => false,
			"has_key" => false,
			"key_hint" => self::HINT(),
			"key_placeholder" => "",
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
	$mod = new mod_model_resource_new;
	$mod->serve();
}
