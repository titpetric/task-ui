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
	const NONE = "Nothing in the index supports that question. Write or extend a doc under the workspace's agent-data that answers it, then rebuild the index.";

	/** EMPTY is the page before a question. */
	const EMPTY = "Type a question about this workspace.";

	/** NOINDEX is the line of a workspace nobody has indexed yet. */
	const NOINDEX = "This workspace has no ask index yet. The index answers from the docs and sources under its agent-data; build it once and ask again.";

	/** NOTE is the hint under the question field. */
	const NOTE = "Answers come from the workspace's agent-data index, built from its docs and sources.";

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
		$indexed = Task\Host::askIndexed($folder);
		list($hits, $none) = self::answers($folder, $query, $indexed);

		if (Task\Route::htmx()) {
			if (!$indexed) {
				$none = "No ask index yet. Open Ask to build it.";
			}

			header("Content-Type: text/html; charset=utf-8");
			echo $view->partial("ask_results.tpl", ["data" => self::fragment($folder, $query, $hits, $none)]);

			return;
		}

		$chrome->heading("Ask", [
			["text" => Task\Route::crumbName($folder), "href" => Task\Route::scoped("/")],
			["text" => "Ask", "href" => ""],
		]);
		$head = new Task\Head("Ask", self::LEAD);
		$view->page([
			"head" => $head->data(),
			"question" => self::block("Ask the index"),
			"answers" => self::block("Answers"),
			"action" => Task\Route::href("/w/" . $folder . "/ask"),
			"build" => Task\Route::href("/w/" . $folder . "/ask/index"),
			"buildLabel" => $indexed ? "Rebuild the index" : "Build the index",
			"note" => self::NOTE,
			"indexed" => $indexed,
			"q" => $query,
			"hits" => $hits,
			"none" => $none,
			"has" => count($hits) > 0,
		], "ask.tpl");
	}

	/** block is a section of the page: its title, with no action of its own. */
	static function block($title) {
		$buttons = new Task\Buttons(true);

		return [
			"title" => $title,
			"note" => "",
			"empty" => "",
			"buttons" => $buttons->data(),
		];
	}

	/** answers is the chunks a question matches, and the line the page says when none does. */
	static function answers($folder, $query, $indexed) {
		if (!$indexed) {
			return [[], self::NOINDEX];
		}

		if ($query === "") {
			return [[], self::EMPTY];
		}

		$hits = Task\Host::ask($folder, $query, self::LIMIT);

		return [$hits, count($hits) === 0 ? self::NONE : ""];
	}

	/** fragment is what the header's input swaps in as a reader types: the best hits, the way to all of them and the line for none. */
	static function fragment($folder, $query, $hits, $none) {
		$out = [];

		foreach ($hits as $hit) {
			$out[] = [
				"path" => $hit["path"],
				"line" => $hit["line"],
				"snippet" => self::snippet($hit["text"]),
			];
		}

		return [
			"action" => Task\Route::href("/w/" . $folder . "/ask"),
			"query" => urlencode($query),
			"show" => $query !== "",
			"has" => count($out) > 0,
			"hits" => $out,
			"none" => $none,
		];
	}

	/** snippet is a chunk's first line, clipped to what a menu row shows. */
	static function snippet($text) {
		$line = trim(explode("\n", $text, 2)[0]);

		if (strlen($line) > 110) {
			$line = substr($line, 0, 107) . "...";
		}

		return $line;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_ask;
	$mod->serve();
}
