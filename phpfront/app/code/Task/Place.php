<?php

namespace Task;

// Place is what a page says about the folder or the directory it is about,
// beyond the jobs and the files: what kind of place it is, the actions on it,
// the checkout it sits in and the rule a run of it is allowed under.
//
// A folder of the catalogue is one of three things, and the three draw
// different actions: a named workspace, a project inside one or at the root,
// or a folder deeper than that, which nothing but its page names. The depth of the
// ID decides, against the named workspaces.
class Place {
	/** SECRETS and SCHEDULES are the instance pages the actions open. */

	/** GIT is the kind of the Jobs table group of the git skill, which pulls. */

	/** id is the folder's, internal for the root. */
	var $id = "";

	/** workspace marks a named workspace's page, project a project's. */
	var $workspace = false;
	var $project = false;

	/** allow is who the place lets run its jobs, beyond admin and runner. */
	var $allow = [];

	static function SECRETS() {
		return "/settings/secrets";
	}

	static function SCHEDULES() {
		return "/schedules";
	}

	static function GIT() {
		return "@git";
	}

	/**
	 * of is the place a folder's ID names, read against the named workspaces:
	 * a workspace at the top, a project one step under a named one or at the
	 * root, and neither below that.
	 */
	static function of($id, $workspaces) {
		$place = new Place;
		$place->id = $id;

		if (Folders::workspaceHome($id)) {
			return $place;
		}

		$parts = explode("/", $id);
		$named = in_array($parts[0], $workspaces, true);
		$depth = count($parts) - 1;

		if ($named && $depth === 0) {
			$place->workspace = true;
		} elseif (($named && $depth === 1) || (!$named && $depth === 0)) {
			$place->project = true;
		}

		return $place;
	}

	/**
	 * root is the place the root's own page is about, which of() cannot read
	 * off an ID.
	 *
	 * internal names no row of the workspace table, so the depth of it reads as
	 * a project at the root; the root is the default workspace itself, and its
	 * page draws a workspace's actions.
	 */
	static function root() {
		$place = new Place;
		$place->id = Route::INTERNAL();
		$place->workspace = true;

		return $place;
	}

	/** kind names what the place is a folder of. */
	function kind() {
		if ($this->workspace) {
			return "workspace";
		}

		if ($this->project) {
			return "project";
		}

		return "folder";
	}

	/** settings is the page that edits the workspace or the project, "" for neither. */
	function settings() {
		if ($this->workspace) {
			return Workspace::pageHref($this->id);
		}

		if ($this->project) {
			$parts = explode("/", $this->id);
			$space = count($parts) > 1 ? $parts[0] : Route::INTERNAL();
			$rest = count($parts) > 1 ? substr($this->id, strlen($space) + 1) : $this->id;

			return Route::href("/w/" . $space . "/settings/projects/" . $rest);
		}

		return "";
	}

	/** keysPage is the keys block of a workspace's settings. */
	function keysPage() {
		return Workspace::keysHref($this->id);
	}

	/** secretsPage is the secrets page of the workspace. */
	function secretsPage() {
		return Workspace::secretsHref($this->id);
	}

	/** schedulesPage is the schedules page, narrowed to the place. */
	function schedulesPage() {
		return Route::href(self::SCHEDULES()) . "?folder=" . Route::queryEscape($this->id);
	}

	/**
	 * menu is the [...] of the head of a place's page: the settings of a
	 * workspace or a project, a workspace's keys and secrets and a schedule,
	 * each behind the reader's own permission.
	 *
	 * title is what the page calls the place, checkout what git answered of
	 * the directory, and root says the page is the root's own: the root
	 * schedules nothing, because its jobs are the instance's and not a
	 * project's.
	 */
	function menu($chrome, $title, $checkout, $root) {
		$menu = new Menu("Actions on " . $title);
		$reads = $chrome->allowed("workspace/view");
		$menu->when($this->workspace && $reads, "edit", "Edit workspace", ["href" => $this->settings()]);
		$menu->when($this->workspace && $reads, "key", "SSH keys", ["href" => $this->keysPage()]);
		$menu->when($this->workspace && $chrome->allowed("secret/view"), "secret", "Secrets", ["href" => $this->secretsPage()]);
		$menu->when($this->project && $chrome->allowed("project/view"), "edit", "Edit project", ["href" => $this->settings()]);

		$placed = $this->workspace || $this->project;
		$menu->when(!$root && $placed && $chrome->allowed("schedule/edit"), "clock", "Add schedule", ["href" => $this->schedulesPage()]);

		if ($this->project && Row::flag($checkout, "found") && $chrome->allowed("project/delete")) {
			$menu->sep();
			$menu->danger("trash", "Remove checkout", [
				"data-delete" => "/api/projects/" . $this->id,
				"data-confirm" => self::removeConfirm($this->id, Row::text($checkout, "remote")),
				"data-confirm-ok" => "Remove checkout",
				"data-next" => Route::href(Project::settingsPath(Project::workspace($this->id, $chrome->workspaces()))),
			]);
		}

		return $menu->data();
	}

	/**
	 * place is the place as a run of it is gated: the ID and the allow list
	 * that decides who may run its jobs.
	 */
	function place() {
		return ["id" => $this->id, "allow" => $this->allow];
	}

	/** removeConfirm is what Remove checkout asks before it removes the folder. */
	static function removeConfirm($id, $remote) {
		if ($remote === "") {
			return "Remove the folder " . $id . " and its checkout? The checkout has no remote to clone it again from.";
		}

		return "Remove the folder " . $id . " and its checkout? You can clone it again from " . $remote . ".";
	}

	/**
	 * git is the line about the checkout a place sits in, as
	 * components/git-line.tpl reads it, null for a place in none.
	 */
	static function git($status) {
		if (!Row::flag($status, "found")) {
			return null;
		}

		$checkout = Row::text($status, "checkout");
		$upstream = Row::text($status, "upstream");
		$ahead = Row::number($status, "ahead");
		$behind = Row::number($status, "behind");
		$dirty = Row::number($status, "dirty");
		$title = "The checkout " . ($checkout === "" ? "at the root" : $checkout);

		if ($upstream !== "") {
			$title .= ", tracking " . $upstream;
		}

		return [
			"title" => $title,
			"branch" => Row::text($status, "branch"),
			"detached" => Row::text($status, "detached"),
			"upstream" => $upstream,
			"ahead" => $ahead,
			"behind" => $behind,
			"dirty" => $dirty,
			"files" => self::files($dirty),
			"clean" => $upstream !== "" && $ahead === 0 && $behind === 0 && $dirty === 0,
			"where" => $checkout === "" ? "the root" : $checkout,
			"changes" => Row::items($status, "changes"),
		];
	}

	/** files words how many files of a checkout git reports as changed. */
	static function files($dirty) {
		if ($dirty === 1) {
			return "1 file changed or untracked";
		}

		return $dirty . " files changed or untracked";
	}

	/**
	 * source is the button that opens a file a place's pipeline reads, as
	 * components/show-source.tpl reads it.
	 */
	static function source($folder, $file, $lines) {
		$label = $lines === 1 ? "Show 1 line" : "Show " . $lines . " lines";

		return [
			"folder" => $folder,
			"file" => $file,
			"label" => $label,
		];
	}

	/**
	 * hours is the rule a run of a place is allowed under, as
	 * components/hours.tpl reads it: the line it prints as, and whether it is
	 * open at the moment of the reading.
	 *
	 * A place with no rule is open always and says so, which is what the empty
	 * text means; so does one whose rule prints as nothing at all.
	 */
	static function hours($text) {
		$read = Host::hours($text);

		return [
			"text" => $text,
			"line" => Row::text($read, "line"),
			"open" => Row::flag($read, "open"),
		];
	}

	/** who is who may run the jobs of a place, which a runner always may. */
	static function who($allow) {
		if (count($allow) === 0) {
			return "admin, runner";
		}

		return "admin, " . implode(", ", $allow);
	}
}
