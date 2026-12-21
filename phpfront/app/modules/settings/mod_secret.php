<?php

// @route GET /settings/secrets/new
// @route GET /settings/secrets/edit

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_secret is the form that adds or changes a variable of the run
// environment: a secret, whose value is encrypted with the instance's key and
// never shown again, or an env entry, whose value the Secrets page lists.
//
// The page reads and does not write. The form posts to /api/secrets, which
// gates it again and encrypts the value; the key does not enter PHP.
class mod_secret implements Module {
	/** LEAD is the sentence under the heading, which both forms share. */
	static function LEAD() {
		return "A variable for the environment of runs. A secret's value is encrypted with the instance's encryption key and never shown again; an env value is listed on the Secrets page. One applies to every workspace, or to one workspace. Saving an existing name replaces its value.";
	}

	/** HINT is what the Value field says the value is for. */
	static function HINT() {
		return "what runs get; may be empty";
	}

	/** KEEPS is what it says of a secret's, which the form never draws. */
	static function KEEPS() {
		return "blank keeps the current value";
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
		$editing = Task\Route::path() === "settings/secrets/edit";

		if (!$editing && !$chrome->allowed("secret/edit")) {
			$view->refused();

			return;
		}

		if ($editing && !$chrome->allowed("secret/view")) {
			$view->refused();

			return;
		}

		$workspaces = new Task\Workspace($chrome->db);
		$steps = Task\Setup::steps($chrome, Task\Setup::SECRETS());

		if (!$editing) {
			$scope = Task\Route::input("scope");

			if ($scope === "") {
				$scope = Task\Workspace::EVERY();
			}

			$title = "Add variable";
			$chrome->heading($title, [
				["text" => "Settings", "href" => "/settings"],
				["text" => Task\Setup::SECRETS(), "href" => Task\Secret::PAGE()],
				["text" => $title, "href" => ""],
			]);

			$head = new Task\Head($title, self::LEAD());
			$view->page([
				"head" => $head->data(),
				"id" => "",
				"name" => "",
				"next" => "/settings/secrets?notice=Variable+added",
				"submit" => "Add variable",
				"hint" => self::HINT(),
				"blank" => false,
				"secret" => true,
				"content" => "",
				"options" => Task\Secret::options($scope, $workspaces->all()),
				"cancel" => Task\Route::href(Task\Secret::PAGE()),
				"trail" => Task\Setup::trail($steps),
			], "secret_form.tpl");

			return;
		}

		$id = Task\Route::input("id");
		$scope = Task\Route::input("scope");
		$name = Task\Route::input("name");
		$secrets = new Task\Secret($chrome->db);
		$row = $secrets->edited($id, $scope, $name);

		if ($row === null) {
			$view->missing(Task\Secret::says($name, $scope));

			return;
		}

		$opened = Task\Host::variable($row->getId());

		if (Task\Row::text($opened, "error") !== "") {
			$view->missing(Task\Secret::says($name, $scope));

			return;
		}

		$secret = $row->getIsSecret() !== 0;
		$title = "Edit " . $row->getName();
		$chrome->heading($title, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::SECRETS(), "href" => Task\Secret::PAGE()],
			["text" => $row->getName(), "href" => ""],
		]);

		$head = new Task\Head($title, self::LEAD());
		$view->page([
			"head" => $head->data(),
			"id" => $row->getId(),
			"name" => $row->getName(),
			"next" => "/settings/secrets?notice=Variable+saved",
			"submit" => "Save",
			"hint" => $secret ? self::KEEPS() : self::HINT(),
			"blank" => $secret,
			"secret" => $secret,
			"content" => Task\Row::text($opened, "content"),
			"options" => Task\Secret::options($row->getScope(), $workspaces->all()),
			"cancel" => Task\Route::href(Task\Secret::PAGE()),
			"trail" => Task\Setup::trail($steps),
		], "secret_form.tpl");
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_secret;
	$mod->serve();
}
