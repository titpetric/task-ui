<?php

// @route GET /settings/secrets
// @route GET /w/{workspace}/settings/secrets

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_secrets lists every variable the runs of this instance are given: the
// secrets, whose values are encrypted and never drawn, and the env entries,
// whose values are.
//
// A value that is drawn is the vault's and not the row's. The row holds
// armour, the instance's encryption key opens it, and the key does not enter
// PHP: Task\Host::variables() answers the value of each env entry by row ID.
//
// The walk stops at the first variable it will not open, so that row and the
// ones after it answer the armour they hold rather than nothing, which is what
// the Go page prints of them, and what stopped the walk is the line above the
// table.
class mod_secrets implements Module {
	/**
	 * TITLE is the heading over the lead.
	 *
	 * The tab and the last crumb say Task\Setup::SECRETS instead, which is the
	 * step's own name: the heading names what the page holds and the crumb
	 * names where it sits.
	 */
	static function TITLE() {
		return "Secrets and env";
	}

	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "Variables for the environment of runs, secret or plain env, applying to every workspace or to one. A secret's value is never shown again; an env value is.";
	}

	/** ADD is the button of the page's own action. */
	static function ADD() {
		return "Add variable";
	}

	/** NO_KEY is why Add is off: nothing can be encrypted without the key. */
	static function NO_KEY() {
		return "The instance has no encryption key yet";
	}

	/** HEADING is what the block above the table is called. */
	static function HEADING() {
		return "Variables";
	}

	/** EMPTY_LINE is what the block says where the instance has no variable. */
	static function EMPTY_LINE() {
		return "No variables yet.";
	}

	/** MASK is what a secret's value column draws in place of the value. */
	static function MASK() {
		return "******";
	}

	/** ENV_HEADING is the block of what the default model adds to a run. */
	static function ENV_HEADING() {
		return "Model environment";
	}

	/** ENV_NOTE is the faint note beside it, which says whose runs it is. */
	static function ENV_NOTE() {
		return "read only, computed from the default model for your runs";
	}

	function name() {
		return "settings";
	}

	function title() {
		return "Settings";
	}

	function icon() {
		return "settings";
	}

	function serve() {
		$chrome = new Task\Chrome;
		$view = new Task\View($this, $chrome);

		if (!$chrome->allowed("secret/view")) {
			$view->refused();

			return;
		}

		// A page under /w/ is one workspace's variables: its own, its
		// folders' and the ones every run gets. The instance page keeps the
		// variables that reach no workspace at all.
		$only = Task\WorkspaceNav::asked();

		if ($only !== "") {
			if ($chrome->requireWorkspace($view) === null) {
				return;
			}

			$chrome->heading(Task\Setup::SECRETS(), [
				["text" => Task\Route::crumbName($only), "href" => Task\Route::scoped("/")],
				["text" => "Settings", "href" => Task\Workspace::pageHref($only)],
				["text" => Task\Setup::SECRETS(), "href" => ""],
			]);
		} else {
			$chrome->heading(Task\Setup::SECRETS(), [
				["text" => "Settings", "href" => "/settings"],
				["text" => Task\Setup::SECRETS(), "href" => ""],
			]);
		}

		$secrets = new Task\Secret($chrome->db);
		$workspaces = new Task\Workspace($chrome->db);
		$rows = $workspaces->all();
		$titles = Task\Secret::titles($rows);
		$found = $secrets->all();

		if ($only !== "") {
			$found = Task\Secret::reaching($found, $only, $workspaces->folders());
		} else {
			$found = self::instanceOnly($found, $workspaces->folders());
		}

		$vault = Task\Host::variables();
		$values = isset($vault["values"]) ? $vault["values"] : [];
		$counts = $secrets->counts();
		$last = $secrets->last();
		$key = Task\Key::folder();
		$steps = Task\Setup::steps($chrome, Task\Setup::SECRETS());
		$head = new Task\Head(self::TITLE(), self::LEAD());
		$buttons = new Task\Buttons;
		$buttons->primary("plus", self::ADD(), self::action($key["instance"], $only));
		$head->buttons($buttons->data());

		$drawn = [];

		foreach ($found as $secret) {
			$drawn[] = $this->row($secret, $chrome, $titles, $values, $counts, $last);
		}

		$view->page([
			"head" => $head->data(),
			"workspace" => $only,
			"every" => Task\Route::href(Task\Secret::PAGE()),
			"block" => self::block(count($found)),
			"error" => isset($vault["error"]) ? $vault["error"] : "",
			"rows" => $drawn,
			"env" => self::env(),
			"envBlock" => [
				"title" => self::ENV_HEADING(),
				"note" => self::ENV_NOTE(),
				"empty" => "",
				"buttons" => [],
			],
			"trail" => Task\Setup::trail($steps),
		], "secrets.tpl");
	}

	/** instanceOnly is the variables of the instance's own workspace: the scope all and the root. */
	static function instanceOnly($found, $folders) {
		$out = [];

		foreach ($found as $secret) {
			$workspace = Task\Workspace::of($secret->getScope(), $folders);

			if ($workspace === "" || $workspace === Task\Route::INTERNAL()) {
				$out[] = $secret;
			}
		}

		return $out;
	}

	/**
	 * action is the attributes of the Add button: the form of a new variable,
	 * opened on the workspace the list is filtered to.
	 *
	 * Without an encryption key the button is off rather than absent, which is
	 * what says the instance cannot encrypt a value yet. The workspace is
	 * escaped as the markup of a link escapes a value written into its query,
	 * because the Go template writes this one itself.
	 */
	static function action($instance, $workspace) {
		if ($instance === "") {
			return ["disabled" => self::NO_KEY()];
		}

		$href = Task\Secret::PAGE() . "/new";

		if ($workspace !== "") {
			$href .= "?scope=" . Task\Workspace::SCOPE() . Task\Route::urlEscape($workspace);
		}

		return ["href" => Task\Route::href($href)];
	}

	/** block is the head of the Variables section: how many there are, and the line for none. */
	static function block($found) {
		return [
			"title" => self::HEADING(),
			"note" => Task\Setup::says($found, "variable", "variables"),
			"empty" => $found === 0 ? self::EMPTY_LINE() : "",
			"buttons" => [],
		];
	}

	/**
	 * row is one variable of the table: its name and kind, its value, the
	 * scope its runs are in, how often it was read and its menu.
	 *
	 * A scope the titles do not name is drawn as it is written, which is a
	 * folder's own scope and a workspace that is gone alike.
	 */
	function row($secret, $chrome, $titles, $values, $counts, $last) {
		$id = $secret->getId();
		$name = $secret->getName();
		$scope = $secret->getScope();
		$title = isset($titles[$scope]) ? $titles[$scope] : "";
		$applies = $title === "" ? $scope : $title;
		$reads = isset($counts[$id]) ? $counts[$id] : 0;
		$secret_value = $secret->getIsSecret() !== 0;
		$value = isset($values[$id]) ? $values[$id] : "";
		$menu = $this->menu($secret, $chrome, $applies);
		$edit = Task\Secret::PAGE() . "/edit?id=" . Task\Route::queryEscape($id);

		return [
			"name" => $name,
			"href" => $chrome->allowed("secret/edit") ? Task\Route::href($edit) : "",
			"secret" => $secret_value,
			"value" => $secret_value ? "" : $value,
			"mask" => self::MASK(),
			"applies" => $applies,
			"reads" => $reads,
			"readsHref" => Task\Route::href(Task\Secret::PAGE() . "/" . $id . "/reads"),
			"read" => self::read($id, $last),
			"menu" => $menu->data(),
		];
	}

	/**
	 * read is the last run that got a variable: when it was, the run it was,
	 * and the job of it, "" where no run ever got the variable.
	 */
	static function read($id, $last) {
		if (!isset($last[$id])) {
			return [
				"run" => "",
				"href" => "",
				"ago" => "",
				"title" => "",
			];
		}

		$row = $last[$id];
		$run = $row->getRunId();
		$at = $row->getCreatedAt();
		$dir = $row->getDir();
		$inside = $dir === "" ? "" : $dir . "/";
		$job = $row->getFolder() . "/" . $inside . $row->getJob();

		return [
			"run" => $run,
			"href" => Task\Route::href("/runs/" . $run),
			"ago" => Task\Clock::ago($at),
			"title" => "Last read " . Task\Clock::read($at) . ": " . $job,
		];
	}

	/**
	 * menu is the actions on one variable: when it changed, its form, its log
	 * of reads, and removing it.
	 *
	 * The form is opened by ID and not by scope and name, because a name is
	 * not unique across the scopes.
	 */
	function menu($secret, $chrome, $applies) {
		$id = $secret->getId();
		$name = $secret->getName();
		$menu = new Task\Menu("Actions on " . $name);
		$edit = Task\Secret::PAGE() . "/edit?id=" . Task\Route::queryEscape($id);
		$menu->detail("Changed", Task\Clock::read($secret->getUpdatedAt()));
		$menu->when($chrome->allowed("secret/edit"), "edit", "Edit", ["href" => Task\Route::href($edit)]);
		$menu->item("list", "Reads", ["href" => Task\Route::href(Task\Secret::PAGE() . "/" . $id . "/reads")]);
		$menu->whenDanger($chrome->allowed("secret/delete"), "trash", "Delete", [
			"data-delete" => "/api/secrets/" . $id,
			"data-confirm" => "Delete " . $name . " from " . $applies . "? Runs stop getting it.",
			"data-confirm-ok" => "Delete",
			"data-next" => "reload",
		]);

		return $menu;
	}

	/**
	 * env is what the integrations add to a run of the reader, which is the
	 * second table: the name of each variable and its value, a credential's
	 * withheld.
	 *
	 * It is the reader's own, so two readers draw two tables: a Who setting
	 * names the readers a service reaches.
	 */
	static function env() {
		$out = [];

		foreach (Task\Host::integrationEnv() as $var) {
			$out[] = [
				"name" => Task\Row::text($var, "name"),
				"value" => Task\Row::text($var, "value"),
				"redacted" => Task\Row::flag($var, "redacted"),
			];
		}

		return $out;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_secrets;
	$mod->serve();
}
