<?php

// @route GET /settings/harnesses/new
// @route GET /settings/harnesses/{id}

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_harness is the form that adds or changes a harness definition: its
// command, argument template and install command.
//
// The page reads and does not write. The form posts to /api/harnesses or
// /api/harnesses/{id}, which gates the change again.
class mod_harness implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "A CLI task-ui runs for an agent profile. The command is found on the run's PATH; the arguments template says how the task and system instructions reach it, and the session templates name or resume a thread's session.";
	}

	/** MISSING is what an ID that names no harness answers. */
	static function MISSING() {
		return "No harness with that ID.";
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

		if ($editing) {
			$store = new Task\Settings\Harnesses($chrome->db);
			$row = $store->row($id);

			if ($row === null) {
				$view->missing(self::MISSING());

				return;
			}
		}

		$name = $row === null ? "" : $row->getName();
		$title = $editing ? "Edit " . $name : "Add harness";
		$chrome->heading($title, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::HARNESSES(), "href" => "/settings/harnesses"],
			["text" => $editing ? $name : $title, "href" => ""],
		]);

		$head = new Task\Head($title, self::LEAD());
		$view->page([
			"head" => $head->data(),
			"editing" => $editing,
			"action" => $editing ? "/api/harnesses/" . Task\Route::pathEscape($id) : "/api/harnesses",
			"method" => $editing ? "PUT" : "POST",
			"id" => $editing ? $id : "",
			"name" => $name,
			"command" => $row === null ? "" : $row->getCommand(),
			"args" => $row === null ? "" : self::listText($row->getArgs()),
			"start_args" => $row === null ? "" : self::listText($row->getStartArgs()),
			"resume_args" => $row === null ? "" : self::listText($row->getResumeArgs()),
			"install" => $row === null ? "" : $row->getInstall(),
			"description" => $row === null ? "" : $row->getDescription(),
			"enabled" => $row === null || $row->getEnabled() != 0,
			"submit" => $editing ? "Save" : "Add harness",
			"next" => $editing ? "/settings/harnesses?notice=Harness+saved" : "/settings/harnesses?notice=Harness+added",
			"cancel" => Task\Route::href("/settings/harnesses"),
		], "harness_form.tpl");
	}

	/** listText is a JSON array of strings as the form's comma separated field shows it. */
	static function listText($raw) {
		$args = json_decode($raw, true);

		if (!is_array($args)) {
			return "";
		}

		return implode(", ", $args);
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_harness;
	$mod->serve();
}
