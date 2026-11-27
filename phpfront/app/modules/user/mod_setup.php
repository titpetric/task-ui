<?php

// @route GET /setup

require "ext/autoload.php";

// mod_setup is the page a new instance opens on: the default admin is signed in,
// and the user that replaces it is named here.
//
// The page reads. The form puts to the root, where the server writes the
// password file, removes the default admin and issues the new session.
class mod_setup implements Module {
	/** NAME is what a user name may be, as the form field's pattern. */
	const NAME = "[a-z0-9][a-z0-9\\-]{0,31}";

	function name() {
		return "user";
	}

	function title() {
		return "Set up";
	}

	function icon() {
		return "logout";
	}

	function tables() {
		return ["user"];
	}

	/** error is the sentence the form comes back with, empty for none. */
	function error($code) {
		switch ($code) {
			case "same":
				return "Choose a name other than admin.";
			case "name":
				return "A user name is lowercase letters, digits and dashes, up to 32.";
			case "password":
				return "A password needs at least 8 characters.";
			case "confirm":
				return "The two passwords differ.";
			case "exists":
				return "That name is taken.";
			case "failed":
				return "The user could not be saved.";
		}

		return "";
	}

	function serve() {
		$chrome = new Task\Chrome;

		if (!Task\Host::setup()) {
			Task\Route::seeOther("/");

			return;
		}

		$chrome->heading("Set up task-ui");

		$view = new Task\View($this, $chrome);
		$view->page(["pattern" => self::NAME, "error" => $this->error(Task\Route::input("error"))], "setup.tpl");
	}
}

if (PHP_SAPI === "http") {
	$mod = new mod_setup;
	$mod->serve();
}
