<?php

namespace Task;

// Recent is the right rail every page draws: the latest runs of jobs and of
// workflows by anyone, merged newest first, under a heading per the hour or
// the day they started in.
//
// The rail is chrome and not a page, so it is built from the same two tables
// the runs module reads and handed to the recents component as one scope.
class Recent {
	/** COUNT is how many entries the rail lists; the rail scrolls. */
	var $db;
	var $runs = null;
	var $flows = null;
	var $notes = null;

	static function COUNT() {
		return 50;
	}

	function __construct($db = null) {
		$this->db = $db === null ? DB::reader() : $db;
		$this->runs = new Runs\Runs($this->db);
		$this->flows = new Workflows\Runs($this->db);
		$this->notes = new Threads\Notes($this->db);
	}

	/**
	 * data is the scope the recents component reads: where the label goes,
	 * and the groups of entries.
	 */
	function data($access, $roles = [], $folders = [], $workspaces = []) {
		return ["href" => "/runs", "groups" => $this->groups($access, $roles, $folders, $workspaces)];
	}

	/**
	 * groups is the entries under the heading of when they started, newest
	 * first.
	 *
	 * The headings read against the wall clock, as "ago" does: frontend.Page
	 * calls view.GroupRecents(time.Now(), ...) while the page around it carries
	 * the instance's Now, so a pinned clock does not move these headings.
	 */
	function groups($access, $roles = [], $folders = [], $workspaces = []) {
		return self::group($this->entries($access, $roles, $folders, $workspaces), Clock::real()->unixnano());
	}

	/**
	 * group puts entries, newest first, under the heading of the hour or the
	 * day they started in. The moment is nanoseconds.
	 *
	 * The moment is a parameter, as view.GroupRecents takes one, so the
	 * headings of a list are what a reading of the clock decides and not what
	 * the clock said while the list was built.
	 */
	static function group($entries, $now) {
		$out = [];

		foreach ($entries as $entry) {
			$label = self::hoursAgo($now - Clock::nanos($entry["at"]));
			$last = count($out) - 1;

			if ($last >= 0 && $out[$last]["label"] === $label) {
				$out[$last]["entries"][] = $entry;

				continue;
			}

			$out[] = ["label" => $label, "entries" => [$entry]];
		}

		return $out;
	}

	/**
	 * entries is the runs and the workflow runs the reader sees, merged
	 * newest first, at most COUNT of them.
	 *
	 * Both lists arrive newest first, so the merge walks them rather than
	 * sorting: a run and a workflow run that started in the same instant keep
	 * the order the Go page's stable sort keeps, the run first. The instant is
	 * read to the nanosecond, because the Go page compares two times and not
	 * two seconds.
	 */
	function entries($access, $roles = [], $folders = [], $workspaces = []) {
		$user = $access === null ? null : $access->user;
		$prompts = $access !== null && $access->allowed("prompt/view");
		$notes = $access !== null && $access->allowed("note/view");
		$runs = [];
		$flows = [];
		$rows = [];
		$threads = [];

		foreach ($this->notes->recent(2 * self::COUNT()) as $note) {
			if (Note::isPrompt($note)) {
				if ($prompts && self::seesPlace($access, $note->getDir(), $folders, $workspaces)) {
					$threads[$note->getId()] = $note;
				}

				continue;
			}

			if ($notes) {
				$threads[$note->getId()] = $note;
			}
		}

		$replies = $this->notes->replies(array_keys($threads));
		$owned = $this->owned($threads, $replies);

		foreach ($this->runs->find(["roots" => true, "limit" => 2 * self::COUNT()]) as $run) {
			if (Run::isPrompt($run) || Run::isNote($run) || isset($owned[$run->getId()])) {
				continue;
			}

			if (Run::seen($user, $run, $prompts, $notes)) {
				$rows[] = $run;
			}
		}

		$children = $this->children($rows, $user, $prompts, $notes);

		foreach ($rows as $run) {
			$id = $run->getId();
			$runs[] = $this->ofRun($run, $access, $roles, $folders, isset($children[$id]) ? $children[$id] : 0);
		}

		$usage = $this->notes->usage(array_keys($threads));

		foreach ($threads as $id => $note) {
			$under = isset($replies[$id]) ? $replies[$id] : [];
			$runs[] = $this->ofThread($note, $under, $roles, isset($usage[$id]) ? $usage[$id] : null);
		}

		foreach ($this->flows->visible($user, self::COUNT()) as $flow) {
			$flows[] = $this->ofFlow($flow, $roles);
		}

		usort($runs, function($one, $other) {
			return Clock::nanos($other["at"]) <=> Clock::nanos($one["at"]);
		});

		return self::merge($runs, $flows, self::COUNT());
	}

	/** owned is the runs a thread and its replies answer, by run ID. */
	function owned($threads, $replies) {
		$out = [];

		foreach ($threads as $id => $note) {
			if ($note->getRunId() !== "") {
				$out[$note->getRunId()] = true;
			}

			foreach (isset($replies[$id]) ? $replies[$id] : [] as $reply) {
				if ($reply->getRunId() !== "") {
					$out[$reply->getRunId()] = true;
				}
			}
		}

		return $out;
	}

	/** seesPlace reports whether the reader sees the place a prompt was asked in. */
	static function seesPlace($access, $place, $folders, $workspaces) {
		if ($place === Route::INTERNAL() || $place === "") {
			return $access === null || count(User::folders($access->user)) === 0;
		}

		return Route::heldHref($place, $folders, $workspaces) !== "";
	}

	/** className is how the rail draws an entry: its own class and the state that colours it. */
	static function className($flow, $state) {
		return "recent" . ($flow ? " flow" : "") . ($state === "" ? "" : " state-" . $state);
	}

	/** ofThread is one thread as the rail reads it: what was asked, where, by whom and how it goes. */
	function ofThread($note, $replies, $roles, $usage = null) {
		$state = self::threadState($note->getState());
		$user = $note->getUserName();

		return [
			"className" => self::className(false, $state),
			"at" => self::threadAt($note, $replies),
			"href" => Route::href("/threads/" . rawurlencode($note->getId())),
			"name" => Threads\Conversation::title($note, $replies),
			"place" => $note->getDir() === "" ? "board" : $note->getDir(),
			"icon" => Note::isPrompt($note) ? "prompt" : "note",
			"state" => $state,
			"ended" => $state === "" || $state === "ok" || $state === "failed",
			"act" => "eye",
			"flow" => false,
			"thread" => true,
			"user" => $user,
			"children" => count($replies),
			"context" => Threads\Timeline::context($usage),
			"title" => "Open the thread by " . $user . ", " . ($state === "" ? "a message" : $state),
			"avatar" => Who::avatar($user, self::role($roles, $user)),
		];
	}

	/** threadState is how a thread's state draws in the rail, as a run's state does. */
	static function threadState($state) {
		switch ($state) {
			case Note::WORKING():
				return "running";
			case "open":
				return "queued";
			case Note::DONE():
				return "ok";
			case Note::FAILED():
				return "failed";
		}

		return "";
	}

	/** threadAt is when a thread last moved: its newest reply, or the thread itself. */
	static function threadAt($note, $replies) {
		$at = $note->getCreatedAt();

		foreach ($replies as $reply) {
			$at = $reply->getCreatedAt();
		}

		return $at;
	}

	/**
	 * children counts the runs each row of the rail dispatched that the
	 * reader sees, by the row's ID.
	 *
	 * One statement answers for the whole rail, over the columns the
	 * permission rule reads: a count a page draws fifty of is not fifty reads.
	 */
	function children($rows, $user, $prompts, $notes) {
		$ids = [];

		foreach ($rows as $run) {
			$ids[] = $run->getId();
		}

		$found = $this->runs->childrenOf($ids);
		$counts = [];

		foreach ($found as $child) {
			if (!Run::seenRow($user, $child, $prompts, $notes)) {
				continue;
			}

			$parent = Row::text($child, "parent_id");
			$counts[$parent] = isset($counts[$parent]) ? $counts[$parent] + 1 : 1;
		}

		return $counts;
	}

	/** merge walks two lists that are each newest first and keeps the first n. */
	static function merge($runs, $flows, $limit) {
		$out = [];
		$i = 0;
		$j = 0;

		while (count($out) < $limit && ($i < count($runs) || $j < count($flows))) {
			if ($j >= count($flows)) {
				$out[] = $runs[$i];
				$i++;

				continue;
			}

			if ($i >= count($runs) || Clock::nanos($flows[$j]["at"]) > Clock::nanos($runs[$i]["at"])) {
				$out[] = $flows[$j];
				$j++;

				continue;
			}

			$out[] = $runs[$i];
			$i++;
		}

		return $out;
	}

	/** ofRun is one run of a job as the component reads it, with the runs it dispatched counted. */
	function ofRun($run, $access, $roles, $folders, $children = 0) {
		$state = $run->getState();
		$name = Run::name($run);
		$user = $run->getUserName();
		$ended = Run::ended($state);
		$act = "eye";

		if (!$ended && self::runnable($run, $access, $folders)) {
			$act = "play";
		}

		return [
			"className" => self::className(false, $state),
			"at" => $run->getStartedAt(),
			"href" => "/runs/" . $run->getId(),
			"name" => Run::lead($run),
			"place" => Run::trail($run),
			"icon" => Run::icon($run),
			"state" => $state,
			"ended" => $ended,
			"act" => $act,
			"flow" => false,
			"thread" => false,
			"user" => $user,
			"children" => $children,
			"context" => "",
			"title" => "Open " . $name . ", " . $user . ", " . $state,
			"avatar" => Who::avatar($user, self::role($roles, $user)),
		];
	}

	/** ofFlow is one run of a workflow as the component reads it. */
	function ofFlow($flow, $roles) {
		$state = $flow->getState();
		$user = $flow->getUserName();

		return [
			"className" => self::className(true, $state),
			"at" => $flow->getStartedAt(),
			"href" => Route::href("/workflows/" . $flow->getWorkflowId()),
			"name" => $flow->getName(),
			"place" => "workflow",
			"icon" => "flow",
			"state" => $state,
			"ended" => Run::ended($state),
			"act" => "eye",
			"flow" => true,
			"thread" => false,
			"user" => $user,
			"children" => 0,
			"context" => "",
			"title" => "Workflow " . $flow->getName() . ", " . $user . ", " . $state,
			"avatar" => Who::avatar($user, self::role($roles, $user)),
		];
	}

	/** role is the role a user acts with, "" for a name no row holds. */
	static function role($roles, $name) {
		return isset($roles[$name]) ? $roles[$name] : "";
	}

	/**
	 * runnable reports whether the reader may start a run's job again, which
	 * is the icon the entry of a run in progress carries. Only such an entry
	 * draws one, so this is asked of a run in progress alone.
	 *
	 * The run names its folder, the directory it ran in and its job, and the
	 * host resolves the job out of those three the way the run did: the jobs
	 * of a directory inside a folder are in no catalogue, and neither are the
	 * four a folder has without declaring them. The rule over the job is the
	 * one the sidebar's own rows are drawn by.
	 */
	static function runnable($run, $access, $folders) {
		if ($access === null) {
			return false;
		}

		$id = $run->getFolder();

		foreach ($folders as $folder) {
			if (Row::text($folder, "id") !== $id) {
				continue;
			}

			$job = Host::job($id, $run->getDir(), $run->getJob());

			return Row::flag($job, "found") && Folders::allows($access, $folder, $job);
		}

		return false;
	}

	/**
	 * hoursAgo is the heading of an entry that started a while ago: whole
	 * hours, then whole days. The since is nanoseconds, because
	 * view.HoursAgo takes a time.Duration and divides it whole.
	 */
	static function hoursAgo($since) {
		$hours = intdiv($since, 3600 * Clock::NANO());

		if ($hours < 1) {
			return "In the last hour";
		}

		if ($hours < 24) {
			return self::plural($hours, "hour") . " ago";
		}

		return self::plural(intdiv($hours, 24), "day") . " ago";
	}

	/** plural words a count: one hour, two hours. */
	static function plural($count, $word) {
		return $count === 1 ? "1 " . $word : $count . " " . $word . "s";
	}
}
