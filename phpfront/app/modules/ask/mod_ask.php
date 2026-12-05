<?php

// @route GET /w/{workspace}/ask

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_ask is a workspace's ask index as a page: a question, and the chunks of
// its docs and symbols that answer it, each with the file, line and time.
//
// The index is built by `task-ui ask index` in the checkout; the page reads it
// through the host, which opens the workspace's index/ask.db.
class mod_ask implements Module {
	/** LEAD is the sentence under the heading. */
	const LEAD = "Ask this workspace's index. Every answer names the file, line and ingest time it came from.";

	/** NONE is the line of a question the index does not support. */
	const NONE = "Nothing in the index supports that question. Write or extend a doc that answers it, then run task-ui ask index.";

	/** EMPTY is the page before a question. */
	const EMPTY = "Type a question about this workspace.";

	/** LIMIT bounds the chunks one answer shows. */
	const LIMIT = 8;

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
		$query = trim(Task\Route::input("q"));
		list($hits, $none) = self::answers($folder, $query);
		$chrome->heading("Ask", [
			["text" => Task\Route::crumbName($folder), "href" => Task\Route::scoped("/")],
			["text" => "Ask", "href" => ""],
		]);
		$head = new Task\Head("Ask", self::LEAD);
		$view->page([
			"head" => $head->data(),
			"action" => Task\Route::href("/w/" . $folder . "/ask"),
			"q" => $query,
			"hits" => $hits,
			"none" => $none,
			"has" => count($hits) > 0,
		], "ask.tpl");
	}

	/** answers is the chunks a question matches, and the line the page says when none does. */
	static function answers($folder, $query) {
		if ($query === "") {
			return [[], self::EMPTY];
		}

		$hits = Task\Host::ask($folder, $query, self::LIMIT);

		return [$hits, count($hits) === 0 ? self::NONE : ""];
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_ask;
	$mod->serve();
}
