<?php

// @route GET /settings/users/new
// @route GET /settings/users/{id}

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_user_form adds a user to the password file, and sends a link that names
// a user by ID to the page that holds their settings.
//
// The page reads and does not write. The form puts to the API, which gates the
// change again and hashes the password.
class mod_user_form implements Module {
	/**
	 * NAME is what a user name may be, as the Name field's pattern.
	 *
	 * MiniTPL compiles any {word} into an echo, and the quantifier {0,31} is
	 * one: a template cannot write the literal, so it arrives as a field of
	 * the scope.
	 */
	static function NAME() {
		return "[a-z0-9][a-z0-9\\-]{0,31}";
	}

	/** GONE is what the page says for an ID no user holds. */
	static function GONE() {
		return "No user with that ID.";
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
		$id = Task\Route::param("id");

		if ($id !== "") {
			$reader = $chrome->user;
			$own = $reader !== null && $reader->getId() === $id;

			if (!$own && !$chrome->allowed("user/view")) {
				$view->refused();

				return;
			}

			$users = new Task\User($chrome->db);
			$user = $users->get($id);

			if ($user === null) {
				$view->missing(self::GONE());

				return;
			}

			$name = Task\Route::pathEscape($user->getName());

			Task\Route::found("/users/" . $name . "/edit");

			return;
		}

		if (!$chrome->allowed("user/edit")) {
			$view->refused();

			return;
		}

		$instance = Task\Host::instance(false);
		$adds = Task\Row::text($instance, "htpasswd") !== "";

		if (!$adds) {
			$view->missing();

			return;
		}

		$chrome->heading("Add user", [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::USERS(), "href" => "/settings/users"],
			["text" => "Add user", "href" => ""],
		]);

		$head = new Task\Head("Add user");
		$steps = Task\Setup::steps($chrome, Task\Setup::USERS());
		$view->page([
			"head" => $head->data(),
			"pattern" => self::NAME(),
			"cancel" => Task\Route::href("/settings/users"),
			"role" => Task\RolePicker::field(Task\User::VIEWER()),
			"trail" => Task\Setup::trail($steps),
		], "user_form.tpl");
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_user_form;
	$mod->serve();
}
