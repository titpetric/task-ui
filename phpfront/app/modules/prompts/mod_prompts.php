<?php

// @route GET /settings/prompts
// @route GET /w/{workspace}/settings/prompts

require "ext/autoload.php";

// mod_prompts is the prompt files a run of a workspace reads: the context the
// workspace starts with, the tools it adds and the map of the rest.
//
// The instance page describes the defaults every workspace starts from; the
// workspace page lists its own files and opens them in the file editor. Every
// file but a managed AGENTS.md writes back to the workspace's context
// repository, committed as the reader.
class mod_prompts implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "The prompt files task-ui composes into a run's context. A workspace starts with the instance's defaults; its own files win, and the nearest AGENTS.md to the work wins over the workspace's.";
	}

	/** INSTANCE is what the instance page says over the defaults. */
	static function INSTANCE() {
		return "These are the defaults task-ui renders into each workspace's <code>agent-data/</code> when it starts. A workspace's copy is edited on its own page.";
	}

	/** NONE is the line of a workspace with no prompt files yet. */
	static function NONE() {
		return "No prompt files yet. task-ui writes them when it creates the workspace.";
	}

	/** EDIT is the note under the file table. */
	static function EDIT() {
		return "AGENTS.md is rendered by task-ui and opens read only. context.md, TOOLS.md and everything else you add here are yours to edit.";
	}

	/** DEFAULTS are the files every workspace starts with, in the order a run reads them. */
	static function DEFAULTS() {
		return [
			[
				"name" => "AGENTS.md",
				"note" => "The root description: the layout, the read order and the rules. Managed.",
			],
			[
				"name" => "prompts/context.md",
				"note" => "Extra context for the user's chats in this workspace.",
			],
			[
				"name" => "prompts/TOOLS.md",
				"note" => "How to create, name, test and retire a tool under tools/.",
			],
			[
				"name" => "prompts/AGENTS.md",
				"note" => "The prompt filename order and its limits. Managed.",
			],
			[
				"name" => "wiki/README.md",
				"note" => "The index of the agent-written wiki, newest first.",
			],
			[
				"name" => "memory/progress.md",
				"note" => "The last session's state and the next step.",
			],
			[
				"name" => "index/tree.md",
				"note" => "The generated map of the workspace's projects.",
			],
		];
	}

	function name() {
		return "prompts";
	}

	function title() {
		return "Prompts";
	}

	function icon() {
		return "file";
	}

	function serve() {
		$chrome = new Task\Chrome;
		$view = new Task\View($this, $chrome);

		if (!$chrome->allowed("prompt/view")) {
			$view->refused();

			return;
		}

		if (Task\WorkspaceNav::asked() === "") {
			$this->instance($chrome, $view);

			return;
		}

		if ($chrome->requireWorkspace($view) === null) {
			return;
		}

		$this->workspace($chrome, $view, $chrome->workspace());
	}

	/** instance is the page of the defaults, on /settings/prompts. */
	function instance($chrome, $view) {
		$chrome->heading("Prompts");
		$head = new Task\Head("Prompts", self::LEAD());
		$view->page([
			"head" => $head->data(),
			"defaults" => self::defaults(),
			"instance" => self::INSTANCE(),
		], "prompts.tpl");
	}

	/** workspace is the page of one workspace's own files. */
	function workspace($chrome, $view, $folder) {
		$id = Task\Workspace::homeId($folder);
		$workspaces = $chrome->workspaces();
		$chrome->heading("Prompts", [
			["text" => Task\Route::crumbName($folder), "href" => Task\Route::scoped("/")],
			["text" => "Prompts", "href" => ""],
		]);
		$chrome->at($folder);
		$head = new Task\Head("Prompts", self::LEAD());
		$listed = Task\Files::listed(Task\Host::listing($id, "prompts", []), $id, $workspaces, true);
		$view->page([
			"head" => $head->data(),
			"files" => ["up" => "", "rows" => self::managed($listed["rows"])],
			"note" => self::EDIT(),
			"none" => self::NONE(),
			"layout" => self::defaults(),
		], "prompts.tpl");
	}

	/** managed turns the editor off for a file task-ui renders. */
	static function managed($rows) {
		foreach ($rows as $index => $row) {
			if ($row["name"] === "AGENTS.md") {
				$rows[$index]["editable"] = false;
			}
		}

		return $rows;
	}

	/** defaults is the seeded files of a workspace's context, in read order. */
	static function defaults() {
		$out = [];

		foreach (self::DEFAULTS() as $row) {
			$out[] = $row;
		}

		return $out;
	}
}

if (PHP_SAPI === "http") {
	$mod = new mod_prompts;
	$mod->serve();
}
