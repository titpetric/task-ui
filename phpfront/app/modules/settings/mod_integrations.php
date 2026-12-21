<?php

// @route GET /settings/integrations

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_integrations is the services task-ui talks to: a card each with what the
// service is for, the settings it takes, and the steps to the credential among
// them.
//
// The page reads and does not write. Save puts to the API, Clear in a card's
// menu deletes through it, and the sync buttons start a run.
//
// Neither half of a card is a row of this database. The registry is Go data,
// down to every field's label and the steps to its token, and the settings are
// secrets the instance key encrypts, a key that does not enter PHP; both
// arrive from Task\Host::integrations(), where a secret crosses as set or empty
// and never as its value.
class mod_integrations implements Module {
	/** LEAD opens the sentence under the heading and KEPT closes it, the key between them. */
	static function LEAD() {
		return "Tokens are encrypted with the instance key ";
	}

	static function KEPT() {
		return "; leave a secret field empty to keep it.";
	}

	/** NONE stands where the instance has no encryption key yet. */
	static function NONE() {
		return '<span class="badge bad">none yet</span>';
	}

	/**
	 * FORGEJO is the one card with a sync behind it: the hook its token
	 * installs, the buttons that run the job and the line on its last run.
	 */
	static function FORGEJO() {
		return "forgejo";
	}

	/** SYNC is the job that syncs the git host, in the default workspace. */
	static function SYNC() {
		return "@forgejo-sync";
	}

	/** The kinds of field, which the field component draws one branch each for. */
	static function SECRET() {
		return "secret";
	}

	static function SELECT() {
		return "select";
	}

	static function TEXT() {
		return "text";
	}

	/** KEEPS is the placeholder of a secret that has a value. */
	static function KEEPS() {
		return "leave empty to keep it";
	}

	/** HOOK says where a sync installs the push hook, and NOHOOK that it installs none. */
	static function HOOK() {
		return "Sync installs the push hook <code>";
	}

	static function HOOKED() {
		return "/api/webhooks/forgejo</code> on every repository it syncs.";
	}

	static function NOHOOK() {
		return "The instance has no public URL (<code>TASK_UI_URL</code>), so sync installs no push hook.";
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

		if (!$chrome->allowed("integration/view")) {
			$view->refused();

			return;
		}

		$chrome->heading(Task\Setup::INTEGRATIONS(), [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::INTEGRATIONS(), "href" => ""],
		]);

		$instance = Task\Host::instance(false);
		$url = Task\Row::text($instance, "url");
		$admin = Task\User::admin($chrome->user);
		$last = $this->sync($chrome);
		$steps = Task\Setup::steps($chrome, Task\Setup::INTEGRATIONS());
		$cards = [];

		foreach (Task\Host::integrations() as $at => $service) {
			$cards[] = $this->card($service, $at + 1, $url, $admin, $last);
		}

		$view->page([
			"head" => $this->head(),
			"cards" => $cards,
			"trail" => Task\Setup::trail($steps),
		], "integrations.tpl");
	}

	/** head is the page head: the heading and the key the settings are stored on. */
	function head() {
		$folder = Task\Key::folder();
		$head = new Task\Head(Task\Setup::INTEGRATIONS(), self::lead($folder));

		return $head->data();
	}

	/**
	 * lead is the sentence under the heading, as HTML: the fingerprint of the
	 * instance's encryption key, which every setting here is stored on.
	 *
	 * The key folder names its encryption key, so the key is the row of that
	 * name and the page reads no scope of its own to find it.
	 */
	static function lead($folder) {
		$named = Task\Row::text($folder, "instance");
		$key = self::NONE();

		foreach ($folder["keys"] as $row) {
			if ($row["name"] === $named) {
				$key = '<b class="mono-break">' . htmlspecialchars($row["fingerprint"], ENT_QUOTES) . "</b>";
			}
		}

		return self::LEAD() . $key . self::KEPT();
	}

	/**
	 * card is one service: its state, its menu, what it is for, the form of
	 * its settings, the steps to its credential and, for the git host, the
	 * sync behind it.
	 */
	function card($service, $number, $url, $admin, $last) {
		$id = $service["id"];
		$title = $service["title"];
		$menu = $this->menu($service);
		$sync = $id === self::FORGEJO();

		return [
			"id" => $id,
			"number" => $number,
			"title" => $title,
			"configured" => $service["configured"],
			"menu" => $menu->data(),
			"desc" => Task\Host::message($service["description"]),
			"api" => "/api/integrations/" . $id,
			"next" => "/settings/integrations?notice=Integration+saved",
			"fields" => $this->fields($service),
			"credential" => $service["credential"],
			"steps" => self::steps($service),
			"hook" => $sync ? self::hook($url) : "",
			"runs" => $sync && $service["configured"] && $admin,
			"sync" => $sync,
			"last" => $last,
		];
	}

	/** menu is the card's own actions: the Clear that takes every setting out. */
	function menu($service) {
		$title = $service["title"];
		$menu = new Task\Menu("Actions on " . $title);
		$menu->danger("trash", "Clear", [
			"data-delete" => "/api/integrations/" . $service["id"],
			"data-confirm" => "Clear every setting of " . $title . "?",
			"data-confirm-ok" => "Clear",
			"data-next" => "reload",
		]);

		return $menu;
	}

	/** fields are the settings the form draws a field for. */
	function fields($service) {
		$out = [];

		foreach ($service["fields"] as $field) {
			$out[] = $this->field($service, $field);
		}

		return $out;
	}

	/** field is one setting as a secret, a list to pick from or a line of text. */
	function field($service, $field) {
		$name = $field["name"];
		$kind = self::kind($field);
		$set = isset($service["set"][$name]) && $service["set"][$name];
		$value = self::value($service, $field);
		$secret = $kind === self::SECRET();

		return [
			"kind" => $kind,
			"id" => $service["id"] . "-" . $name,
			"name" => "values." . $name,
			"label" => $field["label"],
			"wide" => $secret,
			"badge" => $secret ? ($set ? "set" : "empty") : "",
			"tone" => $secret && $set ? "ok" : "",
			"help" => $field["help"],
			"placeholder" => $secret && $set ? self::KEEPS() : $field["placeholder"],
			"value" => $value,
			"options" => self::options($field, $value),
		];
	}

	/** kind is which branch of the form draws the field. */
	static function kind($field) {
		if ($field["secret"]) {
			return self::SECRET();
		}

		if (count($field["options"]) > 0) {
			return self::SELECT();
		}

		return self::TEXT();
	}

	/**
	 * value is what the field holds: the setting as it stands, and the default
	 * where the setting is empty. A secret holds none.
	 */
	static function value($service, $field) {
		$name = $field["name"];
		$value = isset($service["values"][$name]) ? $service["values"][$name] : "";

		if ($value !== "") {
			return $value;
		}

		if (count($field["options"]) > 0) {
			return $field["options"][0];
		}

		return $field["default"];
	}

	/** options are the values the setting takes, the one it holds selected. */
	static function options($field, $value) {
		$out = [];

		foreach ($field["options"] as $option) {
			$out[] = ["value" => $option, "selected" => $option === $value];
		}

		return $out;
	}

	/**
	 * steps are how to get the service's credential, each rendered from the
	 * markdown it is written in.
	 *
	 * The renderer is the one a note's text goes through and not the one a
	 * file goes through: the prose of the registry is written as a note is,
	 * with `code` in it and no smart quotes, and no name in it is a mention.
	 */
	static function steps($service) {
		$out = [];

		foreach ($service["steps"] as $step) {
			$out[] = Task\Host::message($step);
		}

		return $out;
	}

	/**
	 * hook is the line under the git host's steps: the push hook a sync
	 * installs, which is the instance's public URL and the webhook path, and
	 * what an instance with no public URL installs instead, which is nothing.
	 */
	static function hook($url) {
		if ($url === "") {
			return self::NOHOOK();
		}

		return self::HOOK() . htmlspecialchars($url, ENT_QUOTES) . self::HOOKED();
	}

	/**
	 * sync is the last run of the sync job, for the line the git host's card
	 * ends with: how it went, when it ran, who ran it and its report.
	 *
	 * The runner is ahead of the table, so the session is laid over the row
	 * before it is read, as every page that draws a run reads one. The empty
	 * array is no sync yet.
	 */
	function sync($chrome) {
		$runs = new Task\Runs\Runs($chrome->db);
		$found = $runs->find([
			"folder" => Task\Route::INTERNAL(),
			"job" => self::SYNC(),
			"limit" => 1,
		]);

		if (count($found) === 0) {
			return [];
		}

		$run = $found[0];
		$session = Task\Host::session($run->getId());

		Task\Run::overlay($run, $session);

		return [
			"state" => Task\Run::label($run),
			"ago" => Task\Clock::ago($run->getStartedAt()),
			"who" => $run->getUserName(),
			"href" => Task\Route::href("/runs/" . $run->getId()),
		];
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_integrations;
	$mod->serve();
}
