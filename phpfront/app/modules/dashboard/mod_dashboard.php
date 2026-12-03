<?php

// @route GET /

require "ext/autoload.php";

// mod_dashboard is the page the instance opens on: the latest work of every
// workspace, and the same work by the user who ran it.
//
// The two tabs read the run table: a section lists the runs of the last seven
// days the reader may see, and the badge beside its heading counts them.
class mod_dashboard implements Module {
	/** SIZE is how many runs a workspace or a user lists. */
	const SIZE = 8;

	/** SCAN is how many runs a section reads before the reader's own are dropped. */
	const SCAN = 40;

	/** TABS are the two views of the page. */
	const TABS = ["workspaces", "users"];

	function name() {
		return "dashboard";
	}

	function title() {
		return "Dashboard";
	}

	function icon() {
		return "grid";
	}

	function tables() {
		return [];
	}

	function serve() {
		$chrome = new Task\Chrome;
		$chrome->rail = true;
		$chrome->workspacesOnly = true;
		$chrome->heading("Dashboard");
		$view = new Task\View($this, $chrome);
		$processes = $this->processes($chrome);

		if (Task\Route::input("processes") === "1") {
			header("Content-Type: text/html; charset=utf-8");
			echo $view->partial("processes.tpl", ["data_processes" => $processes]);

			return;
		}

		$head = new Task\Head("Dashboard");
		$head->icon("grid");
		$head->menu($this->add($chrome));

		$tab = Task\Route::input("view");
		$tab = in_array($tab, self::TABS, true) ? $tab : self::TABS[0];
		$named = $chrome->workspaces();
		$totals = $this->totals($this->read($chrome), $named);
		$data = [
			"head" => $head->data(),
			"note" => Task\Findings::note($chrome->folders(), $named),
			"tab" => $tab,
			"tabs" => $this->tabs($tab),
			"workspaces" => [],
			"users" => [],
			"processes" => $processes,
		];

		if ($tab === "users") {
			$data["users"] = $this->people($chrome, $totals["users"]);
		} else {
			$data["workspaces"] = $this->spaces($chrome, $totals["spaces"]);
		}

		$view->page($data);
	}

	/**
	 * processes is the live Claude sessions the reader may see: their own, or
	 * every one for an admin, each with the PID and memory its group holds.
	 */
	function processes($chrome) {
		$reader = $chrome->user;
		$admin = $reader !== null && Task\User::admin($reader);
		$id = $reader === null ? "" : $reader->getID();
		$out = [];

		foreach (Task\Host::processes() as $row) {
			if (!$admin && Task\Row::text($row, "user_id") !== $id) {
				continue;
			}

			$thread = Task\Row::text($row, "thread_id");
			$working = Task\Row::flag($row, "active");
			$out[] = [
				"thread" => $thread,
				"href" => Task\Route::href("/threads/" . Task\Route::pathEscape($thread)),
				"question" => Task\Note::excerpt(Task\Row::text($row, "question")),
				"user" => Task\Row::text($row, "user_name"),
				"state" => $working ? "working" : "idle",
				"tone" => $working ? "signal" : "",
				"pid" => Task\Row::number($row, "pid"),
				"memory" => Task\Size::bytes((int)Task\Row::number($row, "rss")),
			];
		}

		return ["rows" => $out, "count" => count($out)];
	}

	/**
	 * add is the head's menu: what the reader may create anywhere, in the
	 * order of the setup, each behind the rule of the page that adds it.
	 *
	 * Adding a user also needs the instance to have a password file, which the
	 * Go page gates on as well. It has one: the configuration fills the path
	 * in where it is unset, so the flag is set on every instance that serves a
	 * page and no binding carries it here.
	 */
	function add($chrome) {
		$menu = new Task\Menu("Add a workspace, project, user, key, secret or workflow");
		$menu->when($chrome->allowed("workspace/edit"), "folder-open", "Add workspace", ["href" => Task\Route::href("/settings/workspaces/new")]);
		$menu->when($chrome->allowed("project/edit"), "folder", "Add project", ["href" => Task\Route::href("/settings/projects/new")]);
		$menu->when($chrome->allowed("user/edit"), "users", "Add user", ["href" => Task\Route::href("/settings/users/new")]);
		$menu->when($chrome->allowed("key/edit"), "key", "Generate key", ["href" => Task\Route::href("/settings/keys/generate")]);
		$menu->when($chrome->allowed("key/edit"), "upload", "Upload key", ["href" => Task\Route::href("/settings/keys/upload")]);
		$menu->when($chrome->allowed("secret/edit"), "secret", "Add secret", ["href" => Task\Route::href("/settings/secrets/new")]);
		$menu->when($chrome->allowed("workflow/edit"), "flow", "Add workflow", ["href" => Task\Route::href("/workflows/new")]);

		return $menu->data();
	}

	/** tabs is the two views, the one being read marked. */
	function tabs($tab) {
		return [
			[
				"label" => "Workspaces",
				"icon" => "folder",
				"href" => Task\Route::href("/"),
				"active" => $tab === "workspaces",
			],
			[
				"label" => "Users",
				"icon" => "users",
				"href" => Task\Route::href("/?view=users"),
				"active" => $tab === "users",
			],
		];
	}

	/**
	 * read is the counted rows of the stats query the reader may see: a
	 * prompt's or the Notes agent's run needs its rule, as it does in a list.
	 */
	function read($chrome) {
		$stats = new Task\Dashboard\Stats($chrome->db);
		$prompts = $chrome->allowed("prompt/view");
		$notes = $chrome->allowed("note/view");
		$out = [];

		foreach ($stats->totals() as $row) {
			$seen = Task\Run::allowed($chrome->user, Task\Row::text($row, "folder"), Task\Row::text($row, "job"), Task\Row::text($row, "user_id"), $prompts, $notes);

			if ($seen) {
				$out[] = $row;
			}
		}

		return $out;
	}

	/**
	 * totals is the counted rows summed by workspace and by user.
	 *
	 * The workspace a folder belongs to is Workspace::split, the same answer
	 * that names it in a link; a run whose user is empty is counted for its
	 * workspace and belongs to no user.
	 */
	function totals($rows, $named) {
		$out = ["spaces" => [], "users" => []];

		foreach ($rows as $row) {
			$space = Task\Workspace::split($named, Task\Row::text($row, "folder"))[0];
			$user = Task\Row::text($row, "user_name");
			$out["spaces"][$space] = self::added($out["spaces"][$space] ?? null, $row);

			if ($user !== "") {
				$out["users"][$user] = self::added($out["users"][$user] ?? null, $row);
			}
		}

		return $out;
	}

	/** added is one counted row added to a running sum, a missing sum started at zero. */
	static function added($sum, $row) {
		if ($sum === null) {
			$sum = [
				"day_runs" => 0,
				"day_failed" => 0,
				"week_runs" => 0,
				"week_failed" => 0,
			];
		}

		foreach ($sum as $key => $value) {
			$sum[$key] = $value + Task\Row::number($row, $key);
		}

		return $sum;
	}

	/** badge is a sum as the heading draws it: the day and the week, each and its failures. */
	static function badge($sum) {
		if ($sum === null) {
			$sum = [
				"day_runs" => 0,
				"day_failed" => 0,
				"week_runs" => 0,
				"week_failed" => 0,
			];
		}

		$day = (int)$sum["day_runs"];
		$week = (int)$sum["week_runs"];
		$dayBad = (int)$sum["day_failed"];
		$weekBad = (int)$sum["week_failed"];

		return [
			"day" => $day,
			"day_bad" => $dayBad,
			"week" => $week,
			"week_bad" => $weekBad,
			"title" => sprintf("Last 24 hours: %d runs, %d failed. Last 7 days: %d runs, %d failed.", $day, $dayBad, $week, $weekBad),
		];
	}

	/** spaces is one section per workspace the reader may see, in the sidebar's order. */
	function spaces($chrome, $sums) {
		$named = $chrome->workspaces();
		$store = new Task\Workspace($chrome->db);
		$titles = $store->titles();
		$out = [];

		// The default workspace has no row on every instance, and its projects are still its own.
		$order = array_values(array_unique(array_merge([Task\Route::INTERNAL], $store->names())));

		foreach ($order as $space) {
			$folders = $this->folders($chrome, $space, $named);

			if ($space !== Task\Route::INTERNAL && count($folders) === 0 && !isset($sums[$space])) {
				continue;
			}

			$out[] = [
				"id" => $space,
				"title" => isset($titles[$space]) && $titles[$space] !== "" ? $titles[$space] : Task\Route::crumbName($space),
				"icon" => $space === Task\Route::INTERNAL ? "terminal" : "folder",
				"href" => Task\Route::href(Task\Route::folderHref($space, $named)),
				"stats" => self::badge($sums[$space] ?? null),
				"runs" => $this->worklist($chrome, $folders, $named, $space),
			];
		}

		return $out;
	}

	/**
	 * folders is the folders of a workspace the reader may open: the catalogue
	 * the reader sees, filtered by Workspace::split, and the workspace's home.
	 */
	function folders($chrome, $space, $named) {
		$out = [];

		foreach ($chrome->folders() as $folder) {
			$id = Task\Row::text($folder, "id");

			if (Task\Workspace::split($named, $id)[0] === $space) {
				$out[] = $id;
			}
		}

		$home = Task\Workspace::homeId($space);

		if (Task\User::sees($chrome->user, $home)) {
			$out[] = $home;
		}

		return array_values(array_unique($out));
	}

	/** worklist is the latest runs of a folder set the reader may see, as a section lists them. */
	function worklist($chrome, $folders, $named, $space) {
		if (count($folders) === 0) {
			return [];
		}

		$runs = new Task\Runs\Runs($chrome->db);
		$seen = new Task\Seen($chrome);
		$found = $seen->of($runs->find(["folders" => $folders, "limit" => self::SCAN]));

		return $this->workrows($chrome, $found, $named, $space);
	}

	/** people is one section per user, the latest runs they started that the reader may see. */
	function people($chrome, $sums) {
		$named = $chrome->workspaces();
		$runs = new Task\Runs\Runs($chrome->db);
		$seen = new Task\Seen($chrome);
		$out = [];

		foreach ($chrome->users->all() as $user) {
			$name = $user->getName();
			$found = $seen->of($runs->find(["user" => $name, "limit" => self::SCAN]));
			$out[] = [
				"name" => $name,
				"who" => $chrome->who()->of($name),
				"stats" => self::badge($sums[$name] ?? null),
				"runs" => $this->workrows($chrome, $found, $named, ""),
			];
		}

		return $out;
	}

	/** workrows is the newest SIZE runs of a list as the table reads them. */
	function workrows($chrome, $found, $named, $space) {
		$threads = new Task\Threads\Notes($chrome->db);
		$threadsOK = $chrome->allowed("prompt/view") || $chrome->allowed("note/view");
		$who = $chrome->who();
		$out = [];

		foreach (array_slice($found, 0, self::SIZE) as $run) {
			$out[] = $this->work($run, $who, $threads, $threadsOK, $named, $space);
		}

		return $out;
	}

	/**
	 * work is one run as the table draws it: where its work is read, what it
	 * ran, the place relative to its workspace and how long it took.
	 */
	function work($run, $who, $threads, $threadsOK, $named, $space) {
		$thread = null;

		if (Task\Run::isPrompt($run) || Task\Run::isNote($run)) {
			$thread = $threads->byRun($run->getId());
		}

		$place = self::place($run, $space);

		return [
			"id" => $run->getId(),
			"state" => Task\Run::label($run),
			"icon" => Task\Run::icon($run),
			"task" => Task\Run::lead($run),
			"href" => $this->href($run, $thread, $threadsOK, $named),
			"command" => $this->command($run, $thread),
			"place" => $place,
			"place_href" => $place === "" ? "" : Task\Route::href(Task\Run::runFolderHref($run, $named)),
			"who" => $who->ofRun($run),
			"ago" => Task\Clock::ago($run->getStartedAt()),
			"stamp" => Task\Clock::read($run->getStartedAt()),
			"took" => Task\Run::duration(Task\Run::elapsed($run)),
		];
	}

	/**
	 * place is where a run ran, with its workspace's folder dropped from a
	 * section of that workspace and the root's own folder drawn as nothing.
	 */
	static function place($run, $space) {
		$place = Task\Run::place($run);

		if ($space === "" || $space === Task\Route::INTERNAL) {
			return $place === Task\Route::INTERNAL ? "" : $place;
		}

		if ($place === $space) {
			return ".";
		}

		if (strpos($place, $space . "/") === 0) {
			return substr($place, strlen($space) + 1);
		}

		return $place;
	}

	/** href is where a run's work is read: its thread, its host, or the page of its job. */
	function href($run, $thread, $threadsOK, $workspaces) {
		if ($thread !== null && $threadsOK) {
			return Task\Route::href("/threads/" . rawurlencode($thread->getId()));
		}

		if (Task\Run::isPrompt($run) || Task\Run::isNote($run)) {
			return $threadsOK ? Task\Route::href("/threads") : "";
		}

		if (Task\Run::isHost($run)) {
			$host = substr($run->getJob(), strlen(Task\Run::HOST_PREFIX));

			return Task\Route::href($host === Task\Run::HOST_ALL ? "/inventory" : "/inventory/hosts/" . rawurlencode($host));
		}

		$href = Task\Run::runJobHref($run, $workspaces);

		return $href === "" ? "" : Task\Route::href($href);
	}

	/** command is what a run runs: the thread's question, else the title a job gave itself. */
	function command($run, $thread) {
		if ($thread !== null) {
			return Task\Note::excerpt($thread->getBody());
		}

		$title = $run->getTitle();

		if ($title !== "") {
			return $title;
		}

		return implode(" ", Task\Run::argList($run));
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_dashboard;
	$mod->serve();
}
