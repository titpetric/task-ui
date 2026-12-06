<?php

// @route POST /w/{workspace}/ask/index

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_ask_index builds a workspace's ask index over its agent-data: the docs,
// prompts and notes a question is answered from.
//
// The build is incremental, so a second press reads every file and writes the
// ones whose hash moved. The page redirects either way, and a failed build
// says what refused it.
class mod_ask_index implements Module {
	function name() {
		return "ask";
	}

	function title() {
		return "Ask";
	}

	function icon() {
		return "magnifier";
	}

	function tables() {
		return [];
	}

	function serve() {
		$chrome = new Task\Chrome;
		$view = new Task\View($this, $chrome);

		if (!$chrome->allowed("workspace/view")) {
			$view->refused();

			return;
		}

		if ($chrome->requireWorkspace($view) === null) {
			return;
		}

		$folder = $chrome->workspace();
		$page = "/w/" . $folder . "/ask";
		$stats = Task\Host::indexAsk($folder);

		if ($stats["error"] !== "") {
			Task\Route::fail($page, "The index did not build: " . $stats["error"]);

			return;
		}

		Task\Route::notice($page, self::said($stats));
	}

	/** said is the line under the heading after a build: what it read, and what it wrote. */
	static function said($stats) {
		if ($stats["changed"] === 0) {
			return "The index is up to date: " . $stats["files"] . " files read, no change.";
		}

		return "Indexed " . $stats["files"] . " files: " . $stats["changed"] . " changed, " . $stats["chunks"] . " chunks written.";
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_ask_index;
	$mod->serve();
}
