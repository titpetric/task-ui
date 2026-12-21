<?php

// @route GET /settings/harnesses

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_harnesses lists the agent CLIs task-ui can run: their command, argument
// definition and install command.
//
// The page reads and does not write. Definitions are edited on their own form;
// Install and Delete put to the API, which gates them again.
class mod_harnesses implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "Agent CLIs task-ui can run. Each definition says how a task is passed to it, its model and system placeholders, and how to install it when it is missing.";
	}

	/** HEADING is the list block heading. */
	static function HEADING() {
		return "Harnesses";
	}

	/** EMPTY_LINE is what the list says with none. */
	static function EMPTY_LINE() {
		return "No harnesses yet.";
	}

	/** INSTALL is the confirmation before running an install command. */
	static function INSTALL() {
		return "? This runs its install command on the server as the task-ui process.";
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

		$chrome->heading(Task\Setup::HARNESSES(), [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::HARNESSES(), "href" => ""],
		]);

		$store = new Task\Settings\Harnesses($chrome->db);
		$defs = $store->all();
		$edits = $chrome->allowed("integration/edit");
		$head = new Task\Head(Task\Setup::HARNESSES(), self::LEAD());
		$buttons = new Task\Buttons;

		if ($edits) {
			$buttons->primary("plus", "Add harness", ["href" => Task\Route::href("/settings/harnesses/new")]);
		}

		$head->buttons($buttons->data());
		$rows = [];

		foreach ($defs as $def) {
			$rows[] = $this->row($def, $edits);
		}

		$view->page([
			"head" => $head->data(),
			"block" => [
				"title" => self::HEADING(),
				"note" => Task\Setup::says(count($rows), "harness", "harnesses"),
				"empty" => count($rows) === 0 ? self::EMPTY_LINE() : "",
				"buttons" => [],
			],
			"rows" => $rows,
		], "harnesses.tpl");
	}

	/** row is one harness definition as the table draws it. */
	function row($def, $edits) {
		$id = $def->getId();
		$name = $def->getName();
		$args = json_decode($def->getArgs(), true);

		if (!is_array($args)) {
			$args = [];
		}

		return [
			"id" => $id,
			"name" => $name,
			"href" => $edits ? Task\Route::href("/settings/harnesses/" . Task\Route::pathEscape($id)) : "",
			"command" => $def->getCommand(),
			"args" => implode(" ", $args),
			"install" => $def->getInstall(),
			"description" => $def->getDescription(),
			"enabled" => $def->getEnabled() != 0,
			"menu" => $this->menu($def, $edits)->data(),
		];
	}

	/** menu is the actions on one harness definition. */
	function menu($def, $edits) {
		$id = $def->getId();
		$name = $def->getName();
		$menu = new Task\Menu("Actions on " . $name);
		$menu->when($edits, "edit", "Edit", ["href" => Task\Route::href("/settings/harnesses/" . Task\Route::pathEscape($id))]);

		if ($edits && $def->getInstall() !== "") {
			$menu->item("download", "Install", [
				"data-api" => "/api/harnesses/" . Task\Route::pathEscape($id) . "/install",
				"data-method" => "POST",
				"data-confirm" => "Install " . $name . self::INSTALL(),
				"data-confirm-ok" => "Install",
				"data-next" => "reload",
				"data-notice" => "Harness installed",
			]);
		}

		$menu->whenDanger($edits, "trash", "Delete", [
			"data-delete" => "/api/harnesses/" . Task\Route::pathEscape($id),
			"data-confirm" => "Delete the harness " . $name . "? Profiles that name it must choose another first.",
			"data-confirm-ok" => "Delete",
			"data-next" => "/settings/harnesses?notice=Harness+deleted",
		]);

		return $menu;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_harnesses;
	$mod->serve();
}
