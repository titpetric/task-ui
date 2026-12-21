<?php

// @route GET /
// @route GET /w/{workspace}
// @route GET /w/{workspace}/dashboard
// @route GET /w/{workspace}/dashboard/user/{id}

require "ext/autoload.php";

// mod_dashboard is the page a workspace opens on: one row per agent, the acts
// of a day, and the last fourteen days as the date navigation.
//
// The instance page at / lists the workspaces and their latest work. A
// workspace page reads only that workspace's runs, and answers a fragment for
// every region htmx swaps: the dashboard, and the panel of one user.
class mod_dashboard implements Module {
	/** SIZE is how many runs a section of the instance page lists. */
	static function SIZE() {
		return 8;
	}

	/** SCAN is how many runs a section reads before the reader's own are dropped. */
	static function SCAN() {
		return 40;
	}

	/** DAYS is how many days the chart and the day navigation cover. */
	static function DAYS() {
		return 14;
	}

	/** ACTS is how many acts a user's panel lists. */
	static function ACTS() {
		return 100;
	}

	/** ACTIVITY is how many runs the project's job breakdown reads. */
	static function ACTIVITY() {
		return 400;
	}

	/** KILLED is how many ended runs of each bad state the process list adds. */
	static function KILLED() {
		return 8;
	}

	/** JOBS is how many jobs the project's activity card lists. */
	static function JOBS() {
		return 12;
	}

	function name() {
		return "dashboard";
	}

	function title() {
		return "Dashboard";
	}

	function icon() {
		return "grid";
	}

	function serve() {
		$chrome = new Task\Chrome;
		$chrome->rail = true;
		$chrome->heading("Dashboard");
		$view = new Task\View($this, $chrome);
		$folder = $chrome->requireWorkspace($view);

		if ($folder === null) {
			return;
		}

		$folder = (string)$folder;
		$processes = $this->processes($chrome, $folder);

		$partial = (string)Task\Route::input("processes");

		if ($partial === "1" || $partial === "list") {
			header("Content-Type: text/html; charset=utf-8");
			echo $view->partial($partial === "list" ? "process_list.tpl" : "processes.tpl", ["data_processes" => $processes]);

			return;
		}

		if ($folder === "") {
			$this->instance($chrome, $view, $processes);

			return;
		}

		$chrome->at($folder);
		$this->workspace($chrome, $view, $folder, $processes);
	}

	/** instance is the index: the workspaces and the latest work of each. */
	function instance($chrome, $view, $processes) {
		$head = new Task\Head("Dashboard");
		$head->icon("grid");
		$named = $chrome->workspaces();
		$totals = $this->totals($this->read($chrome), $named);
		$view->page([
			"head" => $head->data(),
			"note" => Task\Findings::note($chrome->folders(), $named),
			"processes" => $processes,
			"workspaces" => $this->spaces($chrome, $totals["spaces"]),
			"dashboard" => null,
		]);
	}

	/** workspace is the dashboard of one workspace: the chart, the agents and the day's acts. */
	function workspace($chrome, $view, $folder, $processes) {
		$named = $chrome->workspaces();
		$nav = new Task\WorkspaceNav($chrome->db, $chrome->user);
		$stats = new Task\Dashboard\Stats($chrome->db, $nav->id($folder));
		$calendar = $stats->calendar(self::DAYS());
		$today = count($calendar) === 0 ? "" : $calendar[count($calendar) - 1];
		$day = self::pick(Task\Route::input("day"), $calendar, $today);
		$mode = Task\Route::input("view") === "excel" ? "excel" : "table";
		$rows = $this->readDays($stats, $chrome);
		$week = $stats->shift($today, -6);
		$agents = $this->agents($chrome, $rows, $day, $week, $processes, $stats);
		$days = $this->chart($calendar, $rows, $day, $mode, $folder);
		$asked = $this->askedUser($chrome);
		$activity = $this->activity($chrome, $folder, $calendar[0] . " 00:00:00");
		$data = [
			"folder" => $folder,
			"day" => $day,
			"view" => $mode,
			"status" => $this->status($day, $agents),
			"days" => $days,
			"rail" => $this->rail($agents, $day, $mode, $folder, $asked),
			"activity" => $activity,
			"processes" => $processes,
			"table" => $this->table($agents, $days, $rows, $mode, $folder, $day),
			"panel" => $this->panel($chrome, $asked, $day, $mode, $folder, $named, $agents, $stats),
		];

		if ($asked !== "" && $data["panel"]["missing"]) {
			$view->missing("No such user.");

			return;
		}

		if ($asked !== "") {
			if (Task\Route::htmx()) {
				header("Content-Type: text/html; charset=utf-8");
				echo $view->partial("dashboard_user.tpl", ["data_panel" => $data["panel"]]);

				return;
			}
		} elseif (Task\Route::htmx()) {
			header("Content-Type: text/html; charset=utf-8");
			echo $view->partial("dashboard.tpl", $data);

			return;
		}

		$head = new Task\Head("Dashboard", "The project's jobs and processes, and the acts of the last fourteen days.");
		$view->page([
			"head" => $head->data(),
			"processes" => $processes,
			"dashboard" => $data,
		]);
	}

	/** askedUser is the user the panel is open on, "" for none. */
	function askedUser($chrome) {
		$id = (string)Task\Route::param("id", "");

		if ($id === "") {
			$id = Task\Route::input("user");
		}

		if ($id === "" || $chrome->users->get($id) === null) {
			return "";
		}

		return $id;
	}

	/** pick is the day the page reads, today for a day outside the chart's window. */
	static function pick($asked, $calendar, $today) {
		if (preg_match('/^\d{4}-\d{2}-\d{2}$/', $asked) === 1 && in_array($asked, $calendar, true)) {
			return $asked;
		}

		return $today;
	}

	/** readDays is the day rows of the run table the reader may see. */
	function readDays($stats, $chrome) {
		$seen = new Task\Seen($chrome);

		return $seen->rows($stats->daily(self::DAYS()));
	}

	/**
	 * processes is the process manager's rows: every automation in flight and
	 * every live Claude session the reader may see, each with what may be done
	 * to it. The last column of the table is actions.
	 *
	 * A folder filters them to one workspace, "" for every workspace.
	 */
	function processes($chrome, $folder = "") {
		$reader = $chrome->user;
		$admin = $reader !== null && Task\User::admin($reader);
		$id = $reader === null ? "" : $reader->getID();
		$named = $chrome->workspaces();
		$seen = new Task\Seen($chrome);
		$runs = new Task\Runs\Runs($chrome->db);
		$out = [];

		foreach (array_reverse(Task\Host::running()) as $held) {
			$run = $runs->get(Task\Row::text($held, "id"));

			if ($run === null || Task\Run::isPrompt($run) || Task\Run::isNote($run) || count($seen->of([$run])) === 0) {
				continue;
			}

			$space = Task\Workspace::split($named, $run->getFolder())[0];

			if ($folder !== "" && $space !== $folder) {
				continue;
			}

			$root = $space === Task\Route::INTERNAL();
			$out[] = [
				"kind" => "run",
				"id" => $run->getId(),
				"title" => $run->getJob(),
				"href" => Task\Route::href("/runs/" . $run->getId()),
				"workspace" => $root ? "instance" : $space,
				"workspaceHref" => $root ? "" : Task\Route::href("/w/" . rawurlencode($space)),
				"who" => $chrome->who()->ofRun($run),
				"state" => $run->getState(),
				"tone" => "signal",
				"pid" => "",
				"detail" => Task\Clock::ago($run->getStartedAt()),
				"memory" => "",
				"stop" => $run->getId(),
			];
		}

		foreach (Task\Host::processes() as $row) {
			if (!$admin && Task\Row::text($row, "user_id") !== $id) {
				continue;
			}

			$space = Task\Workspace::split($named, Task\Row::text($row, "folder"))[0];

			if ($folder !== "" && $space !== $folder) {
				continue;
			}

			$thread = Task\Row::text($row, "thread_id");
			$working = Task\Row::flag($row, "active");
			$out[] = [
				"kind" => "claude",
				"id" => $thread,
				"title" => Task\Note::excerpt(Task\Row::text($row, "question")),
				"href" => Task\Route::href("/threads/" . Task\Route::pathEscape($thread)),
				"workspace" => $space === Task\Route::INTERNAL() ? "instance" : $space,
				"workspaceHref" => $space === Task\Route::INTERNAL() ? "" : Task\Route::href("/w/" . rawurlencode($space)),
				"who" => $chrome->who()->of(Task\Row::text($row, "user_name")),
				"state" => $working ? "working" : "idle",
				"tone" => $working ? "signal" : "",
				"pid" => Task\Row::number($row, "pid"),
				"detail" => $working ? "working" : self::idleAgo(Task\Row::text($row, "idle")),
				"memory" => Task\Size::bytes((int)Task\Row::number($row, "rss")),
				"stop" => $thread,
			];
		}

		$ended = $this->killed($chrome, $folder);

		return [
			"rows" => array_merge($out, $ended),
			"count" => count($out),
			"killed" => count($ended),
		];
	}

	/** killed is the runs that ended badly in the window, newest first. */
	function killed($chrome, $folder) {
		$named = $chrome->workspaces();
		$seen = new Task\Seen($chrome);
		$runs = new Task\Runs\Runs($chrome->db);
		$threads = new Task\Threads\Notes($chrome->db);
		$threadsOK = $chrome->allowed("prompt/view") || $chrome->allowed("note/view");
		$found = [];

		foreach ([Task\Run::FAILED(), Task\Run::KILLED(), Task\Run::STOPPED()] as $state) {
			$filter = ["state" => $state, "limit" => self::KILLED()];

			if ($folder !== "") {
				$filter["workspace"] = $folder;
			}

			foreach ($seen->of($runs->find($filter)) as $run) {
				$found[$run->getId()] = $run;
			}
		}

		usort($found, function($one, $other) {
			return strcmp($other->getStartedAt(), $one->getStartedAt());
		});

		$out = [];

		foreach (array_slice($found, 0, self::KILLED()) as $run) {
			$thread = $threads->byRun($run->getId());
			$restart = $thread === null ? "" : self::replyOf($threads, $thread, $run->getId());
			$space = Task\Workspace::split($named, $run->getFolder())[0];
			$title = $thread === null ? Task\Run::lead($run) : Task\Note::excerpt($thread->getBody());
			$where = $thread === null ? Task\Route::href("/runs/" . rawurlencode($run->getId())) : Task\Route::href("/threads/" . rawurlencode($thread->getId()));

			$out[] = [
				"kind" => $thread === null ? "failed" : "thread",
				"id" => $run->getId(),
				"title" => $title === "" ? $run->getJob() : $title,
				"href" => $threadsOK ? $where : "",
				"workspace" => $space === Task\Route::INTERNAL() ? "instance" : $space,
				"workspaceHref" => $space === Task\Route::INTERNAL() ? "" : Task\Route::href("/w/" . rawurlencode($space)),
				"who" => $chrome->who()->ofRun($run),
				"state" => $run->getState(),
				"tone" => "bad",
				"pid" => "",
				"detail" => Task\Clock::ago($run->getStartedAt()),
				"memory" => "",
				"stop" => "",
				"restart" => $restart,
				"rerun" => $run->getId(),
			];
		}

		return $out;
	}

	/** activity groups the project's runs by job, with each job's acts and failures. */
	function activity($chrome, $folder, $from) {
		$named = $chrome->workspaces();
		$folders = $this->folders($chrome, $folder, $named);

		if (count($folders) === 0) {
			return [
				"rows" => [],
				"total" => 0,
				"failed" => 0,
				"empty" => true,
			];
		}

		$runs = new Task\Runs\Runs($chrome->db);
		$seen = new Task\Seen($chrome);
		$threads = new Task\Threads\Notes($chrome->db);
		$threadsOK = $chrome->allowed("prompt/view") || $chrome->allowed("note/view");
		$groups = [];
		$total = 0;
		$failed = 0;

		foreach ($seen->of($runs->find([
			"folders" => $folders,
			"from" => $from,
			"limit" => self::ACTIVITY(),
		])) as $run) {
			$threaded = Task\Run::isPrompt($run) || Task\Run::isNote($run);
			$key = $run->getJob() . "|" . ($threaded ? $run->getUserName() : "");
			$bad = self::bad($run->getState());
			$total++;

			if (!isset($groups[$key])) {
				$thread = $threaded ? $threads->byRun($run->getId()) : null;
				$groups[$key] = [
					"lead" => Task\Run::lead($run),
					"trail" => self::place($run, $folder),
					"href" => $this->href($run, $thread, $threadsOK, $named),
					"state" => $run->getState(),
					"tone" => self::tone($run->getState()),
					"ago" => Task\Clock::ago($run->getStartedAt()),
					"stamp" => Task\Clock::read($run->getStartedAt()),
					"started" => $run->getStartedAt(),
					"runs" => 0,
					"failed" => 0,
					"width" => 0,
					"bad" => 0,
					"title" => "",
				];
			}

			$groups[$key]["runs"]++;
			if ($bad) {
				$groups[$key]["failed"]++;
				$failed++;
			}
		}

		$max = 1;

		foreach ($groups as $group) {
			$max = max($max, $group["runs"]);
		}

		foreach ($groups as $key => $group) {
			$groups[$key]["width"] = (int)round(100 * $group["runs"] / $max);
			$groups[$key]["bad"] = (int)round(100 * $group["failed"] / $max);
			$groups[$key]["title"] = sprintf("%d acts, %d failed", $group["runs"], $group["failed"]);
		}

		$out = array_values($groups);
		usort($out, function($one, $other) {
			return strcmp($other["started"], $one["started"]);
		});

		return [
			"rows" => array_slice($out, 0, self::JOBS()),
			"total" => $total,
			"failed" => $failed,
			"empty" => count($out) === 0,
		];
	}

	/** bad reports whether a state is one a run ended badly in. */
	static function bad($state) {
		return $state === Task\Run::FAILED() || $state === Task\Run::KILLED() || $state === Task\Run::STOPPED();
	}

	/** tone is the colour a state's badge takes. */
	static function tone($state) {
		if (self::bad($state)) {
			return "bad";
		}

		return $state === Task\Run::RUNNING() || $state === Task\Run::QUEUED() ? "signal" : "";
	}

	/** replyOf is the reply a run wrote, the note a restart rolls the thread back to. */
	static function replyOf($threads, $thread, $runID) {
		$replies = $threads->replies([$thread->getId()]);
		$found = "";

		foreach ($replies[$thread->getId()] ?? [] as $reply) {
			if ($reply->getRunId() === $runID) {
				$found = $reply->getId();
			}
		}

		return $found;
	}

	/** idleAgo is how long a session has been idle, "-" for one the host gave no moment for. */
	static function idleAgo($stamp) {
		if (!is_string($stamp) || preg_match('/^\d{4}-\d{2}-\d{2}T/', $stamp) !== 1) {
			return "-";
		}

		$at = DateTime::parse(Task\Clock::CLOCK(), $stamp);

		return Task\Clock::ago($at->in(Time\Location::utc())->format(Task\Clock::STORED()));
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

		foreach ($named as $space) {
			$folders = $this->folders($chrome, $space, $named);

			if (count($folders) === 0 && !isset($sums[$space])) {
				continue;
			}

			$out[] = [
				"id" => $space,
				"title" => isset($titles[$space]) && $titles[$space] !== "" ? $titles[$space] : Task\Route::crumbName($space),
				"icon" => "folder",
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
		$found = $seen->of($runs->find(["folders" => $folders, "limit" => self::SCAN()]));

		return $this->workrows($chrome, $found, $named, $space);
	}

	/**
	 * agents is one row per user who ran or is running in the window: the acts
	 * of the chosen day, the week, the palette colour and the last start.
	 */
	function agents($chrome, $rows, $day, $week, $processes, $stats) {
		$who = $chrome->who();
		$people = [];
		$live = [];

		foreach ($processes["rows"] as $proc) {
			if ($proc["state"] === "working" && $proc["user"] !== "") {
				$live[$proc["user"]] = ($live[$proc["user"]] ?? 0) + 1;
			}
		}

		foreach ($rows as $row) {
			$name = (string)Task\Row::text($row, "user_name");

			if ($name === "") {
				continue;
			}

			if (!isset($people[$name])) {
				$people[$name] = $this->agent($chrome, $name, (string)Task\Row::text($row, "user_id"), $who);
			}

			$runs = (int)Task\Row::number($row, "runs");
			$bad = (int)Task\Row::number($row, "failed");
			$on = (string)Task\Row::text($row, "day");
			$seen = (string)Task\Row::text($row, "last_seen");

			if ($on === $day) {
				$people[$name]["day_runs"] += $runs;
				$people[$name]["day_failed"] += $bad;
			}

			if ($on >= $week) {
				$people[$name]["week_runs"] += $runs;
				$people[$name]["week_failed"] += $bad;
			}

			if ($seen > $people[$name]["last_seen"]) {
				$people[$name]["last_seen"] = $seen;
			}
		}

		foreach ($live as $name => $count) {
			if (!isset($people[$name])) {
				$people[$name] = $this->agent($chrome, $name, "", $who);
			}

			$people[$name]["running"] = $count;
		}

		$artifacts = $stats->artifacts();

		foreach ($people as $name => $agent) {
			$people[$name]["artifacts"] = $artifacts[$name] ?? 0;
			$people[$name]["last_ago"] = $agent["last_seen"] === "" ? "-" : Task\Clock::ago($agent["last_seen"]);
			$people[$name]["last_stamp"] = $agent["last_seen"] === "" ? "" : Task\Clock::read($agent["last_seen"]);
			$people[$name]["success"] = $agent["week_runs"] === 0 ? "-" : (string)round(100 * ($agent["week_runs"] - $agent["week_failed"]) / $agent["week_runs"]) . "%";
		}

		$out = array_values($people);
		usort($out, function($one, $other) {
			if ($one["day_runs"] !== $other["day_runs"]) {
				return $other["day_runs"] <=> $one["day_runs"];
			}

			if ($one["week_runs"] !== $other["week_runs"]) {
				return $other["week_runs"] <=> $one["week_runs"];
			}

			return strcasecmp($one["name"], $other["name"]);
		});

		return $out;
	}

	/** agent is one user's row before the window is counted. */
	function agent($chrome, $name, $id, $who) {
		if ($id === "") {
			$user = $chrome->users->byName($name);
			$id = $user === null ? "" : $user->getId();
		}

		return [
			"id" => $id,
			"name" => $name,
			"color" => Task\AgentColor::of($name),
			"who" => $who->of($name),
			"day_runs" => 0,
			"day_failed" => 0,
			"week_runs" => 0,
			"week_failed" => 0,
			"running" => 0,
			"artifacts" => 0,
			"success" => "-",
			"last_seen" => "",
			"last_ago" => "-",
			"last_stamp" => "",
		];
	}

	/**
	 * chart is the fourteen days as bars: the chosen day marked, each bar a
	 * link to the day it counts, and the sums over the window.
	 */
	function chart($calendar, $rows, $day, $mode, $folder) {
		$sums = [];

		foreach ($rows as $row) {
			$on = (string)Task\Row::text($row, "day");
			$sums[$on]["runs"] = ($sums[$on]["runs"] ?? 0) + (int)Task\Row::number($row, "runs");
			$sums[$on]["failed"] = ($sums[$on]["failed"] ?? 0) + (int)Task\Row::number($row, "failed");
		}

		$max = 0;
		$total = 0;
		$failed = 0;

		foreach ($sums as $on => $sum) {
			$max = max($max, $sum["runs"]);
			$total += $sum["runs"];
			$failed += $sum["failed"];
		}

		$bars = [];
		$last = count($calendar);

		foreach ($calendar as $index => $on) {
			$runs = $sums[$on]["runs"] ?? 0;
			$bad = $sums[$on]["failed"] ?? 0;
			$height = $max === 0 || $runs === 0 ? 1 : max(3, (int)round($runs / $max * 30));
			$query = "day=" . $on . ($mode === "excel" ? "&view=excel" : "");
			$stamp = Task\Clock::format($on . " 00:00:00", "2 Jan");
			$level = $runs === 0 ? 0 : min(4, 1 + (int)floor(3 * $runs / $max));
			$active = $on === $day;
			$today = $index === $last - 1;

			$bars[] = [
				"day" => $on,
				"x" => $index * 10 + 1,
				"y" => 34 - $height,
				"height" => $height,
				"label" => Task\Clock::format($on . " 00:00:00", "Mon"),
				"stamp" => $stamp,
				"runs" => $runs,
				"failed" => $bad,
				"level" => $level,
				"active" => $active,
				"today" => $today,
				"class" => "day hit-" . $level . ($bad > 0 ? " bad" : "") . ($active ? " active" : "") . ($today ? " today" : ""),
				"title" => sprintf("%s: %d acts, %d failed", $stamp, $runs, $bad),
				"href" => Task\Route::href("/w/" . $folder . "/dashboard?" . $query),
				"hx" => Task\Route::href("/w/" . $folder . "/dashboard?" . $query),
				"focus" => "day-" . $on,
			];
		}

		return [
			"bars" => $bars,
			"total" => $total,
			"failed" => $failed,
			"label" => $day === "" ? "" : Task\Clock::format($day . " 00:00:00", "Mon 2 Jan"),
			"folder" => $folder,
		];
	}

	/** rail is the agents as chips under the chart, one act count each. */
	function rail($agents, $day, $mode, $folder, $selected) {
		$out = [];

		foreach ($agents as $agent) {
			$query = "day=" . $day . ($mode === "excel" ? "&view=excel" : "");
			$out[] = [
				"id" => $agent["id"],
				"name" => $agent["name"],
				"who" => $agent["who"],
				"color" => $agent["color"],
				"count" => $agent["day_runs"],
				"running" => $agent["running"],
				"selected" => $agent["id"] !== "" && $agent["id"] === $selected,
				"class" => "dash-chip" . ($agent["id"] !== "" && $agent["id"] === $selected ? " active" : ""),
				"href" => Task\Route::href("/w/" . $folder . "/dashboard?" . $query . ($agent["id"] === "" ? "" : "&user=" . rawurlencode($agent["id"]))),
				"hx" => $agent["id"] === "" ? "" : Task\Route::href("/w/" . $folder . "/dashboard/user/" . rawurlencode($agent["id"]) . "?" . $query),
				"focus" => "user-" . $agent["id"],
			];
		}

		return ["rows" => $out, "empty" => count($out) === 0];
	}

	/** table is the region under the chart: the agent table or the Excel matrix. */
	function table($agents, $days, $rows, $mode, $folder, $day) {
		$plain = "day=" . $day;
		$excel = $plain . "&view=excel";

		return [
			"mode" => $mode,
			"day" => $days["label"],
			"folder" => $folder,
			"plain_class" => "dash-view" . ($mode === "excel" ? "" : " active"),
			"excel_class" => "dash-view" . ($mode === "excel" ? " active" : ""),
			"plain_href" => Task\Route::href("/w/" . $folder . "/dashboard?" . $plain),
			"plain_hx" => Task\Route::href("/w/" . $folder . "/dashboard?" . $plain),
			"excel_href" => Task\Route::href("/w/" . $folder . "/dashboard?" . $excel),
			"excel_hx" => Task\Route::href("/w/" . $folder . "/dashboard?" . $excel),
			"rows" => $mode === "excel" ? [] : $agents,
			"excel" => $mode === "excel" ? $this->excel($agents, $days, $rows, $folder) : [],
			"empty" => count($agents) === 0,
		];
	}

	/** excel is every agent by every day of the chart, the acts and the failures of each cell. */
	function excel($agents, $days, $rows, $folder) {
		$cells = [];
		$max = 1;
		$known = [];

		foreach ($days["bars"] as $bar) {
			$known[$bar["day"]] = true;
		}

		foreach ($rows as $row) {
			$name = (string)Task\Row::text($row, "user_name");
			$on = (string)Task\Row::text($row, "day");

			if ($name === "" || $on === "" || !isset($known[$on])) {
				continue;
			}

			$cells[$name][$on]["runs"] = ($cells[$name][$on]["runs"] ?? 0) + (int)Task\Row::number($row, "runs");
			$cells[$name][$on]["failed"] = ($cells[$name][$on]["failed"] ?? 0) + (int)Task\Row::number($row, "failed");
			$max = max($max, $cells[$name][$on]["runs"]);
		}

		$out = [];
		$totals = [];

		foreach ($agents as $agent) {
			$line = [];
			$sum = 0;
			$bad = 0;

			foreach ($days["bars"] as $index => $bar) {
				$cell = $cells[$agent["name"]][$bar["day"]] ?? ["runs" => 0, "failed" => 0];
				$cell["level"] = $cell["runs"] === 0 ? 0 : min(4, 1 + (int)floor(3 * $cell["runs"] / $max));
				$cell["title"] = sprintf("%s: %d acts, %d failed", $bar["stamp"], $cell["runs"], $cell["failed"]);
				$cell["day"] = $bar["day"];
				$line[] = $cell;
				$totals[$index] = ($totals[$index] ?? 0) + $cell["runs"];
				$sum += $cell["runs"];
				$bad += $cell["failed"];
			}

			$out[] = [
				"name" => $agent["name"],
				"href" => $agent["who"]["href"],
				"color" => $agent["color"],
				"cells" => $line,
				"total" => $sum,
				"failed" => $bad,
			];
		}

		$sums = [];

		foreach ($totals as $index => $count) {
			$sums[] = ["count" => $count, "day" => $days["bars"][$index]["day"]];
		}

		return [
			"days" => $days["bars"],
			"rows" => $out,
			"totals" => $sums,
			"folder" => $folder,
		];
	}

	/** panel is the acts of one user on the chosen day, or the hint a closed panel draws. */
	function panel($chrome, $id, $day, $mode, $folder, $named, $agents, $stats) {
		$query = "day=" . $day . ($mode === "excel" ? "&view=excel" : "");
		$closed = [
			"empty" => true,
			"missing" => false,
			"class" => "dash-panel empty",
			"hint" => "Pick an agent to see the day's acts.",
			"close_href" => "",
			"close_hx" => "",
		];

		if ($id === "") {
			return $closed;
		}

		$user = $chrome->users->get($id);

		if ($user === null) {
			return [
				"empty" => true,
				"missing" => true,
				"class" => "dash-panel empty",
				"hint" => "No such user.",
				"close_href" => "",
				"close_hx" => "",
			];
		}

		$name = $user->getName();
		$agent = null;

		foreach ($agents as $row) {
			if ($row["name"] === $name) {
				$agent = $row;

				break;
			}
		}

		if ($agent === null) {
			$agent = $this->agent($chrome, $name, $id, $chrome->who());
		}

		$runs = new Task\Runs\Runs($chrome->db, $stats->workspace);
		$seen = new Task\Seen($chrome);
		$found = $seen->of($runs->find([
			"user" => $name,
			"from" => $day . " 00:00:00",
			"to" => $stats->shift($day, 1) . " 00:00:00",
			"limit" => self::ACTS(),
		]));
		$acts = [];

		foreach ($this->workrows($chrome, $found, $named, "", self::ACTS()) as $row) {
			$acts[] = [
				"id" => $row["id"],
				"time" => substr(Task\Clock::read($row["started"]), 11, 5),
				"task" => $row["task"],
				"icon" => $row["icon"],
				"href" => $row["href"],
				"state" => $row["state"],
				"took" => $row["took"],
				"place" => $row["place"],
			];
		}

		return [
			"empty" => false,
			"missing" => false,
			"class" => "dash-panel",
			"name" => $name,
			"id" => $id,
			"color" => $agent["color"],
			"who" => $agent["who"],
			"day" => $day,
			"day_label" => Task\Clock::format($day . " 00:00:00", "Mon 2 Jan"),
			"runs" => $agent["day_runs"],
			"failed" => $agent["day_failed"],
			"week" => $agent["week_runs"],
			"success" => $agent["success"],
			"last" => $agent["last_ago"],
			"acts" => $acts,
			"close_href" => Task\Route::href("/w/" . $folder . "/dashboard?" . $query),
			"close_hx" => Task\Route::href("/w/" . $folder . "/dashboard?" . $query . "&panel=0"),
		];
	}

	/** status is the sentence the swap announces to a screen reader. */
	function status($day, $agents) {
		$acts = 0;
		$failed = 0;

		foreach ($agents as $agent) {
			$acts += $agent["day_runs"];
			$failed += $agent["day_failed"];
		}

		$label = $day === "" ? "This day" : Task\Clock::format($day . " 00:00:00", "Mon 2 Jan");

		return sprintf("%s: %d acts by %d agents, %d failed.", $label, $acts, count($agents), $failed);
	}

	/** workrows is the newest runs of a list as the table reads them. */
	function workrows($chrome, $found, $named, $space, $limit = self::SIZE()) {
		$threads = new Task\Threads\Notes($chrome->db);
		$threadsOK = $chrome->allowed("prompt/view") || $chrome->allowed("note/view");
		$who = $chrome->who();
		$out = [];

		foreach (array_slice($found, 0, $limit) as $run) {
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
			"started" => $run->getStartedAt(),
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

		if ($space === "" || $space === Task\Route::INTERNAL()) {
			return $place === Task\Route::INTERNAL() ? "" : $place;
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
			$host = substr($run->getJob(), strlen(Task\Run::HOST_PREFIX()));

			return Task\Route::href($host === Task\Run::HOST_ALL() ? "/inventory" : "/inventory/hosts/" . rawurlencode($host));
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
