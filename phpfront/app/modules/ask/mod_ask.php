<?php

// @route GET /w/{workspace}/ask

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_ask is a workspace's ask index as a page: a question, the sources that
// answer it rendered as markdown, and the draft that sends them to Claude.
//
// The index reads the workspace's context and its projects' checkouts. A
// question may name what it is about, the way `workspace:name project:name
// limit:5` writes it, and the answer names the workspace and project of every
// source so a reader knows where it came from.
class mod_ask implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "Ask the workspace's index: its context and its projects' sources. Every answer names the workspace, project, file and lines behind it, and opens the source.";
	}

	/** NONE is the line of a question the index does not support. */
	static function NONE() {
		return "Nothing in the index supports that question. Write or extend a doc under the workspace's context or a project, then rebuild the index.";
	}

	/** EMPTY is the page before a question. */
	static function EMPTY() {
		return "Type a question about this workspace.";
	}

	/** NOINDEX is the line of a workspace nobody has indexed yet. */
	static function NOINDEX() {
		return "This workspace has no ask index yet. The index reads its agent-data and its projects' sources; build it once and ask again.";
	}

	/** NOTE is the hint under the question field. */
	static function NOTE() {
		return "Narrow with workspace:<name>, project:<name> or limit:<n>.";
	}

	/** LIMIT bounds the sources one answer shows. */
	static function LIMIT() {
		return 8;
	}

	/** MOST bounds the sources ranked before a project narrows them. */
	static function MOST() {
		return 40;
	}

	function name() {
		return "ask";
	}

	function title() {
		return "Ask";
	}

	function icon() {
		return "magnifier";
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
		$text = trim(Task\Route::input("q"));
		$workspaces = [];

		foreach ($chrome->workspaces() as $id) {
			if (Task\User::sees($chrome->user, $id)) {
				$workspaces[] = $id;
			}
		}

		$workspaces[] = $folder;
		$scope = self::route($text, $folder, $workspaces);
		$indexed = Task\Host::askIndexed($scope["workspace"]);
		list($hits, $none, $answer, $problem) = self::answers($scope, $indexed);

		if (Task\Route::htmx()) {
			if (!$indexed) {
				$none = "No ask index yet. Open Ask to build it.";
			}

			header("Content-Type: text/html; charset=utf-8");
			echo $view->partial("ask_results.tpl", ["data" => self::fragment($folder, $text, $hits, $none)]);

			return;
		}

		$chrome->heading("Ask", [
			["text" => Task\Route::crumbName($folder), "href" => Task\Route::scoped("/")],
			["text" => "Ask", "href" => ""],
		]);
		$head = new Task\Head("Ask", self::LEAD());
		$draft = $scope["query"] === "" ? "" : self::draft($scope, $hits);
		$view->page([
			"head" => $head->data(),
			"question" => self::block("Ask the index"),
			"answerblock" => self::block("Answer"),
			"answers" => self::block("Sources"),
			"prompt" => self::block("Ask Claude"),
			"action" => Task\Route::href("/w/" . $folder . "/ask"),
			"build" => Task\Route::href("/w/" . $folder . "/ask/index"),
			"buildLabel" => $indexed ? "Rebuild the index" : "Build the index",
			"note" => self::NOTE(),
			"indexed" => $indexed,
			"editor" => Task\Composer::field([
				"name" => "q",
				"value" => $scope["query"],
				"rows" => 3,
				"label" => "A question",
				"placeholder" => "How is a workspace deployed?",
				"mentions" => false,
				"toolbar" => "inline",
			]),
			"composer" => self::composer($chrome, $folder, $draft, $indexed && $scope["query"] !== ""),
			"q" => $scope["query"],
			"scope" => self::scoped($scope, $indexed, count($hits)),
			"hits" => $hits,
			"answer" => self::answerHtml($answer, $hits),
			"error" => $problem,
			"answered" => $answer !== "" || $problem !== "",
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

	/** route answers the workspace, project, limit and text a question's scope directives name. */
	static function route($text, $workspace, $workspaces) {
		$scope = [
			"workspace" => $workspace,
			"project" => "",
			"limit" => self::LIMIT(),
			"query" => "",
		];
		$words = [];

		foreach (preg_split('/\s+/', trim($text)) as $word) {
			if ($word === "" || preg_match('/^(workspace|ws|project|limit):(\S*)$/i', $word, $match) !== 1) {
				$words[] = $word;
				continue;
			}

			$key = strtolower($match[1]);
			$value = trim($match[2], "/");

			if ($key === "ws") {
				$key = "workspace";
			}

			if ($key === "limit") {
				$scope["limit"] = max(1, min(20, (int)$value));
			} elseif ($value !== "") {
				$scope[$key] = $value;
			}
		}

		if ($scope["workspace"] !== $workspace && !in_array($scope["workspace"], $workspaces, true)) {
			$scope["workspace"] = $workspace;
		}

		$scope["query"] = trim(implode(" ", $words));

		return $scope;
	}

	/** answers is the documents a question matches, the generated answer and the line for none. */
	static function answers($scope, $indexed) {
		if (!$indexed) {
			return [[], self::NOINDEX(), "", ""];
		}

		if ($scope["query"] === "") {
			return [[], self::EMPTY(), "", ""];
		}

		$reply = Task\Host::askAnswer($scope["workspace"], $scope["project"], $scope["query"], $scope["limit"]);
		$out = [];

		foreach ($reply["sources"] as $source) {
			$out[] = self::hit($source);
		}

		return [
			$out,
			count($out) === 0 ? self::NONE() : "",
			(string)$reply["answer"],
			(string)$reply["error"],
		];
	}

	/** answerHtml renders an answer with its [n] citations linked to the document sources. */
	static function answerHtml($answer, $hits) {
		if (trim($answer) === "") {
			return "";
		}

		$links = [];

		foreach ($hits as $index => $hit) {
			$links[$index + 1] = $hit["href"];
		}

		$linked = preg_replace_callback('/\[(\d+)\](?!\()/', function($match) use ($links) {
			$number = (int)$match[1];

			return isset($links[$number]) ? "[" . $match[1] . "](" . $links[$number] . ")" : $match[0];
		}, $answer);

		return Task\Host::markdown($linked, Task\Files::FILES(), "");
	}

	/** hit is one source as the page reads it: where it is, how to open it and its full text as markdown. */
	static function hit($hit) {
		$path = $hit["path"];
		$prefix = $hit["prefix"];
		$rel = $prefix !== "" && strpos($path, $prefix . "/") === 0 ? substr($path, strlen($prefix) + 1) : $path;

		return [
			"workspace" => $hit["workspace"],
			"project" => $hit["project"],
			"path" => $path,
			"rel" => $rel,
			"lines" => self::lines($hit["line"], $hit["end"]),
			"href" => Task\Files::FILES() . Task\Route::escapePath($path),
			"html" => Task\Host::markdown($hit["text"], Task\Files::FILES(), dirname($path)),
			"text" => $hit["text"],
			"ingested_at" => $hit["ingested_at"],
		];
	}

	/** lines is where a source is: one line, or the range a sentence spans. */
	static function lines($from, $to) {
		return $to > $from ? $from . "-" . $to : (string)$from;
	}

	/** projected reports a source in the project a question names, by its root or the folder it opens under. */
	static function projected($hit, $project) {
		if ($project === "") {
			return true;
		}

		$want = strtolower(trim($project, "/"));
		$path = strtolower($hit["path"]);

		return strtolower($hit["project"]) === $want || $path === $want || strpos($path, $want . "/") === 0 || strpos($path, "/" . $want . "/") !== false;
	}

	/** scoped is the line that names what a question searched and how many sources answered. */
	static function scoped($scope, $indexed, $count) {
		if (!$indexed || $scope["query"] === "") {
			return "";
		}

		$bits = ["workspace " . $scope["workspace"]];

		if ($scope["project"] !== "") {
			$bits[] = "project " . $scope["project"];
		}

		$bits[] = $count === 1 ? "1 source" : $count . " sources";

		return implode(", ", $bits);
	}

	/** draft is the prompt the page preloads: the question and the sources it matched, ready to send to Claude. */
	static function draft($scope, $hits) {
		$out = [
			$scope["query"],
			"",
			"Answer from these sources from the workspace index. Cite the file and the lines.",
		];

		foreach ($hits as $hit) {
			$where = $hit["workspace"];

			if ($hit["project"] !== "") {
				$where .= "/" . $hit["project"];
			}

			$out[] = "";
			$out[] = "### " . $where . " " . $hit["rel"] . ":" . $hit["lines"];
			$out[] = "";
			$out[] = self::fenced($hit["text"]);
		}

		return implode("\n", $out);
	}

	/** fenced is a source's text in a code fence longer than any run of backticks it holds. */
	static function fenced($text) {
		if (strlen($text) > 1600) {
			$text = substr($text, 0, 1597) . "...";
		}

		$fence = "~~~";

		while (strpos($text, $fence) !== false) {
			$fence .= "~";
		}

		return $fence . "\n" . $text . "\n" . $fence;
	}

	/** composer is the page's send box, the Threads one, prefilled with the question and its sources. */
	static function composer($chrome, $folder, $draft, $show) {
		if (!$show || !$chrome->allowed("prompt/edit") || !Task\Host::claude()) {
			return null;
		}

		$composer = Task\Composer::blank($chrome, "");
		$composer["editor"]["value"] = $draft;
		$composer["editor"]["rows"] = 8;
		$composer["editor"]["placeholder"] = "Ask Claude with these sources";
		$composer["editor"]["label"] = "Ask Claude";
		$composer["place"] = $folder;
		$composer["origin"] = "ask";
		$composer["next"] = Task\Route::href("/threads/{id}");

		return $composer;
	}

	/** fragment is the source list a live Ask request returns: the best sources, the way to all of them and the line for none. */
	static function fragment($folder, $text, $hits, $none) {
		$out = [];

		foreach ($hits as $hit) {
			$out[] = [
				"path" => $hit["rel"],
				"line" => $hit["lines"],
				"snippet" => self::snippet($hit["text"]),
			];
		}

		return [
			"action" => Task\Route::href("/w/" . $folder . "/ask"),
			"query" => urlencode($text),
			"show" => trim($text) !== "",
			"has" => count($out) > 0,
			"hits" => $out,
			"none" => $none,
		];
	}

	/** snippet is a source's first line, clipped to what a menu row shows. */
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
