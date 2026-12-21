<?php

// @route GET /settings/harnesses/new

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_harness_new is the form that adds a harness definition: its command,
// argument template and install command.
//
// The page reads and does not write. The form posts to /api/harnesses, which
// gates the change again.
class mod_harness_new implements Module {
	/** TITLE is the heading, the last crumb and what the browser tab says. */
	static function TITLE() {
		return "Add harness";
	}

	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "A CLI task-ui runs for an agent profile. The command is found on the run's PATH; the arguments template says how the task and system instructions reach it, and the session templates name or resume a thread's session.";
	}

	/** NEXT is where the script goes once the harness is added. */
	static function NEXT() {
		return "/settings/harnesses?notice=Harness+added";
	}

	/** SUBMIT is what the button of the form says. */
	static function SUBMIT() {
		return "Add harness";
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
			["text" => Task\Setup::HARNESSES(), "href" => "/settings/harnesses"],
			["text" => self::TITLE(), "href" => ""],
		]);

		$head = new Task\Head(self::TITLE(), self::LEAD());
		$view->page([
			"head" => $head->data(),
			"editing" => false,
			"action" => "/api/harnesses",
			"method" => "POST",
			"id" => "",
			"name" => "",
			"command" => "",
			"args" => "",
			"start_args" => "",
			"resume_args" => "",
			"install" => "",
			"description" => "",
			"enabled" => true,
			"submit" => self::SUBMIT(),
			"next" => self::NEXT(),
			"cancel" => Task\Route::href("/settings/harnesses"),
		], "harness_form.tpl");
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_harness_new;
	$mod->serve();
}
