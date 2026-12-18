<?php

// @route GET /settings/harnesses/{id}

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_harness_edit is the form that changes a harness definition.
//
// The page reads and does not write. The form puts to /api/harnesses/{id},
// which gates the change again.
class mod_harness_edit implements Module {
	/** LEAD is the sentence under the heading. */
	const LEAD = "A CLI task-ui runs for an agent profile. The command is found on the run's PATH; the arguments template says how the task and system instructions reach it.";

	/** NEXT is where the script goes once the harness is saved. */
	const NEXT = "/settings/harnesses?notice=Harness+saved";

	/** SUBMIT is what the button of the form says. */
	const SUBMIT = "Save";

	/** MISSING is what an ID that names no harness answers. */
	const MISSING = "No harness with that ID.";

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

		$store = new Task\Settings\Harnesses($chrome->db);
		$row = $store->row(Task\Route::param("id"));

		if ($row === null) {
			$view->missing(self::MISSING);

			return;
		}

		$id = $row->getId();
		$name = $row->getName();
		$title = "Edit " . $name;
		$args = json_decode($row->getArgs(), true);

		if (!is_array($args)) {
			$args = [];
		}

		$chrome->heading($title, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::HARNESSES, "href" => "/settings/harnesses"],
			["text" => $name, "href" => ""],
		]);

		$head = new Task\Head($title, self::LEAD);
		$steps = Task\Setup::steps($chrome, Task\Setup::HARNESSES);
		$view->page([
			"head" => $head->data(),
			"editing" => true,
			"action" => "/api/harnesses/" . Task\Route::pathEscape($id),
			"method" => "PUT",
			"id" => $id,
			"name" => $name,
			"command" => $row->getCommand(),
			"args" => implode(", ", $args),
			"install" => $row->getInstall(),
			"description" => $row->getDescription(),
			"submit" => self::SUBMIT,
			"next" => self::NEXT,
			"cancel" => Task\Route::href("/settings/harnesses"),
			"trail" => Task\Setup::trail($steps),
		], "harness_form.tpl");
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_harness_edit;
	$mod->serve();
}
