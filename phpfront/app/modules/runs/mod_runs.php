<?php

// @route GET /runs

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_runs lists every run the reader may see, newest first, a page at a
// time: the filters narrow it, and the table follows the runs topic so a run
// that starts goes on top and one that ends changes in place.
class mod_runs implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "Every run, by anyone, newest first. Attach to a running job from here; closing the window doesn't stop it.";
	}

	function name() {
		return "runs";
	}

	function title() {
		return "Runs";
	}

	function icon() {
		return "list";
	}

	function serve() {
		$chrome = new Task\Chrome;
		$chrome->heading("Runs", [["text" => "Runs", "href" => ""]]);
		$view = new Task\View($this, $chrome);
		$named = $chrome->workspaces();
		$runs = new Task\Runs\Runs;
		$size = Task\Pager::size();
		$form = [
			"workspace" => self::workspace(Task\Route::input("workspace"), $named),
			"job" => Task\Route::input("job"),
			"state" => Task\Route::input("state"),
			"user" => Task\Route::input("user"),
			"n" => (string)$size,
			"batch" => Task\Route::input("batch"),
			"from" => self::stamp(Task\Route::input("from")),
			"to" => self::stamp(Task\Route::input("to")),
		];
		$before = Task\Route::input("before");
		$after = Task\Route::input("after");
		// One row more than the page holds: the row that tells whether the
		// list goes on, which paging drops again. The query narrows to the
		// folders the reader may see, so the page is not filled with rows
		// Seen is about to drop.
		//
		// The comments sit here and not among the keys: `phpscript fmt`
		// moves a comment out of an array literal and leaves it after the
		// statement. See docs/todo-correction.md.
		$filter = [
			"workspace" => $form["workspace"],
			"folders" => Task\User::folders($chrome->user),
			"job" => $form["job"],
			"dir" => Task\Route::input("dir"),
			"state" => $form["state"],
			"user" => $form["user"],
			"batch" => $form["batch"],
			"from" => $form["from"],
			"to" => $form["to"],
			"before" => $before,
			"after" => $after,
			"limit" => $size + 1,
		];
		$matched = $runs->find($filter);
		$seen = new Task\Seen($chrome);
		$found = $seen->of($matched);
		$page = Task\Pager::paged($found, $size, $before, $after);
		$workspaces = $chrome->workspaces();
		$summarize = Task\Host::claude();
		$rows = [];

		foreach ($page["rows"] as $run) {
			$rows[] = $this->row($run, $chrome, $workspaces, $summarize);
		}

		$head = new Task\Head("Runs", self::LEAD());
		$kept = [
			"workspace" => $form["workspace"],
			"job" => $form["job"],
			"state" => $form["state"],
			"user" => $form["user"],
			"n" => Task\Route::input("n"),
			"batch" => $form["batch"],
			"dir" => Task\Route::input("dir"),
		];
		$query = [];

		foreach ($kept as $key => $value) {
			if ($value !== "") {
				$query[$key] = $value;
			}
		}

		$clear = Task\Route::href("/runs") . (count($query) === 0 ? "" : "?" . http_build_query($query));
		$filters = new Task\Filters(Task\Route::href("/runs"), "filters", "Filter");
		$filters->htmx();
		$filters->field([
			"name" => "workspace",
			"label" => "Workspace",
			"type" => "select",
			"id" => "runs-workspace",
			"empty" => "all workspaces",
			"options" => Task\Filters::choices($named, $form["workspace"]),
		]);
		$filters->field([
			"name" => "job",
			"label" => "Job",
			"value" => $form["job"],
		]);
		$filters->field([
			"name" => "state",
			"label" => "State",
			"type" => "select",
			"id" => "runs-state",
			"empty" => "any state",
			"options" => Task\Filters::choices(Task\Run::states(), $form["state"]),
		]);
		$filters->field([
			"name" => "user",
			"label" => "By",
			"type" => "select",
			"id" => "runs-user",
			"empty" => "anyone",
			"options" => Task\Filters::choices($this->users($chrome), $form["user"]),
		]);
		$filters->field([
			"name" => "n",
			"label" => "Page size",
			"type" => "select",
			"id" => "page-size",
			"labelClass" => "page-size",
			"options" => Task\Filters::choices(Task\Pager::SIZES(), $form["n"]),
		]);
		if ($form["from"] !== "") {
			$filters->hidden("from", $form["from"]);
		}

		if ($form["to"] !== "") {
			$filters->hidden("to", $form["to"]);
		}

		$data = [
			"head" => $head->data(),
			"form" => $form,
			"filters" => $filters->data(),
			"clear" => $clear,
			"folders" => $named,
			"states" => Task\Run::states(),
			"users" => $this->users($chrome),
			"sizes" => Task\Pager::SIZES(),
			"fold" => ["id" => "runs-activity", "label" => "Activity"],
			"activity" => $this->activity($seen, $runs, $filter),
			"toolFold" => ["id" => "runs-tooling", "label" => "Tooling"],
			"tooling" => $this->tooling($form["from"], $form["to"]),
			"summarize" => $summarize,
			"rows" => $rows,
			"pager" => Task\Pager::of("/runs", $page["prev"], $page["next"]),
		];

		if (Task\Route::htmx()) {
			header("Content-Type: text/html; charset=utf-8");
			echo $view->partial("view.tpl", ["data" => $data]);

			return;
		}

		$view->page($data);
	}

	/**
	 * activity is the charts above the table: the same filter over the whole
	 * window and not over the page, so a reader who pages through the list
	 * sees one chart of what the filter holds.
	 *
	 * The cursors come off and the limit becomes the charts' own, which is
	 * more runs than the days hold on a busy instance. The duration line is
	 * one job's alone and this page mixes jobs, so the charts draw without
	 * it.
	 *
	 * The clock is the server's, which the heading says, and the charts count
	 * their days in its zone.
	 *
	 * The window is read as rows and stays rows: five thousand of them, for
	 * five numbers each. Hydrating a model per row to read those cost 274ms of
	 * a 2s page and its stamps were parsed three times over, so charted() asks
	 * for the six columns the filter and the charts read and nothing else.
	 */
	function activity($seen, $runs, $filter) {
		$query = [
			"workspace" => $filter["workspace"] ?? "",
			"job" => $filter["job"] ?? "",
			"state" => $filter["state"] ?? "",
			"user" => $filter["user"] ?? "",
			"batch" => $filter["batch"] ?? "",
		];
		$window = self::window($filter["from"] ?? "", $filter["to"] ?? "");
		$filter["before"] = "";
		$filter["after"] = "";
		$filter["from"] = "";
		$filter["to"] = "";
		$filter["limit"] = Task\Activity::LIMIT();

		$matched = $runs->charted($filter);
		$found = $seen->rows($matched);
		$days = Task\Activity::rows($found);
		$now = Task\Clock::now();
		$charts = new Task\Activity($days, $now, Task\Activity::DAYS(), false, "/runs", $query, $window, "#runs-view");

		return $charts->data();
	}

	/** window is the two edges of a selected chart bar, [] for an incomplete or empty one. */
	static function window($from, $to) {
		$start = Task\Clock::parse($from);
		$end = Task\Clock::parse($to);

		if ($start === null || $end === null || $start->unix() >= $end->unix()) {
			return [];
		}

		if ($end->unix() - $start->unix() > 7 * 86400) {
			return [];
		}

		return ["from" => $start, "to" => $end];
	}

	/**
	 * tooling is the panel under the charts: what the tools inside the runs
	 * spent their time on, which atkins recorded and not task-ui.
	 *
	 * It takes the selected window and no other filter. The rows are tools
	 * and the filters here are over runs, so a workspace or a user narrows
	 * nothing atkins knows about.
	 */
	function tooling($from = "", $to = "") {
		$report = Task\Host::tooling();
		$now = Task\Clock::now();
		$panel = new Task\Tooling($report, $now, self::window($from, $to));

		return $panel->data();
	}

	/**
	 * row is one run of the table, its cells and the menu of what the reader
	 * may do to it.
	 *
	 * The runner is ahead of the table, so the session is laid over the row by
	 * Task\Run::overlay before a cell is read, and the windows watching the
	 * run are counted from the same session.
	 *
	 * summarize says the reader has a token for Claude, which the summary of
	 * an ended run needs.
	 */
	function row($run, $chrome, $workspaces, $summarize) {
		$id = $run->getId();
		$session = Task\Host::session($id);
		$live = Task\Row::flag($session, "live");
		$message = Task\Run::overlay($run, $session);
		$state = $run->getState();
		$ended = Task\Run::ended($state);
		$job = $run->getJob();
		$menu = new Task\Menu("Actions on the run of " . $job);
		$menu->detail("Run", $id, true);
		$menu->detail("Started", Task\Clock::read($run->getStartedAt()));
		$menu->item("file", "Open the run's page", ["href" => Task\Route::href("/runs/" . $id)]);
		$menu->when($run->getCastPath() !== "" && $ended, "play", "Replay the recording", [
			"data-replay" => $id,
			"data-replay-title" => Task\Run::name($run),
			"data-replay-who" => $run->getUserName(),
		]);
		// The summary is read from the API at the root and not under the
		// theme's mount, as every data-* endpoint of a page is.
		$menu->when($summarize && $ended, "note", "Summary", [
			"data-summary" => "/api/runs/" . $id . "/summary",
			"data-summary-page" => Task\Route::href("/runs/" . $id),
			"data-summary-title" => Task\Run::name($run),
			"title" => "Claude's summary of the output",
		]);
		$menu->when($live && !$ended, "stop", "Stop", ["data-stop" => $id]);
		$menu->whenDanger($live && !$ended, "trash", "Kill", ["data-kill" => $id]);
		$space = Task\Workspace::split($workspaces, $run->getFolder())[0];
		$root = $space === Task\Route::INTERNAL();

		return [
			"id" => $id,
			"ago" => Task\Clock::ago($run->getStartedAt()),
			"stamp" => Task\Clock::read($run->getStartedAt()),
			"place" => $root ? Task\Run::place($run) : $space,
			"folderHref" => $root ? "" : "/w/" . rawurlencode($space),
			"job" => $run->getJob(),
			"jobHref" => Task\Run::runJobHref($run, $workspaces),
			"who" => $chrome->who()->ofRun($run),
			"started" => Task\Run::started($run->getStartedAt()),
			"duration" => Task\Run::duration(Task\Run::elapsed($run)),
			"state" => Task\Run::label($run),
			"message" => $state === Task\Run::QUEUED() ? $message : "",
			"title" => $run->getTitle(),
			"watching" => Task\Row::number($session, "attached"),
			"attach" => $ended ? "View" : "Attach",
			"menu" => $menu->data(),
		];
	}

	/** workspace keeps a workspace the reader may see, "" for one they may not. */
	static function workspace($asked, $named) {
		return in_array($asked, $named, true) ? $asked : "";
	}

	/** users is the names of the users, sorted, for the filter. */
	function users($chrome) {
		$out = array_keys($chrome->who()->roles);
		sort($out);

		return $out;
	}

	/** stamp keeps a window edge a chart link carries, or "" for one in no shape a stamp reads. */
	static function stamp($value) {
		return preg_match('/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/', $value) === 1 ? $value : "";
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_runs;
	$mod->serve();
}
