<?php

namespace Task;

// Sidebar draws the top block of the sidebar: the modules whose modinfo.php
// enabled a row, in the order the table holds, and what each one links.
//
// The modules are the front's own, read from their modinfo.php. The table
// holds their order and their hidden flag and nothing else about them: a
// row's title, icon and rule are the module's own.
class Sidebar {
	/** VIEW and MODULE are the two places a link opens. */

	/** SETTINGS is the one rule that is not a permission path. */

	/** MODULE_RULE is the rule of a row that opens a module, model/sidebar.go's RuleModule. */

	/** SCOPED are the rows a workspace owns, which the index lists none of. */

	/** store is the settings module, which owns the table. */
	var $store;

	/** modules is the front's own modules, read once when the block is drawn. */
	var $modules;

	/** user is whose order the block reads, "" for the instance's own. */
	var $user;

	/** workspace is the folder the page is in, which a settings link is scoped by. */
	var $workspace;

	static function VIEW() {
		return "view";
	}

	static function MODULE() {
		return "module";
	}

	static function SETTINGS() {
		return "settings";
	}

	static function MODULE_RULE() {
		return "module";
	}

	static function SCOPED() {
		return ["/workflows", "/threads", "/artifacts", "/schedules", "/ask"];
	}

	function __construct($db = null, $modules = null, $user = "", $workspace = "") {
		require_once dirname(__DIR__) . "/modules.php";

		$this->store = new Settings\Sidebars($db);
		$this->modules = $modules === null ? task_modules() : $modules;
		$this->workspace = $workspace;
		$this->user = $user;
	}

	/** all is every row, hidden ones included, in the reader's order. */
	function all() {
		return $this->store->mine($this->user);
	}

	/** byHref is one row by its link, or null. */
	function byHref($href) {
		return $this->store->byHref($href);
	}

	/** order writes the reader's position and hidden flag of each link. */
	function order($hrefs, $hidden) {
		if ($this->user === "") {
			return $this->store->order($hrefs, $hidden);
		}

		return $this->store->orderUser($this->user, $hrefs, $hidden);
	}

	/**
	 * owned is the rows a workspace owns, linked under its prefix, less the
	 * hidden rows and the rows whose rule the reader lacks.
	 */
	function owned($access, $workspace, $path) {
		$settings = self::settings($access);
		$out = [];

		foreach (self::listing($this->modules, $this->all()) as $row) {
			if ($row["hidden"] || !self::ready($row["needs"]) || !self::sees($row["rule"], $access, $settings)) {
				continue;
			}

			if (!in_array($row["href"], self::SCOPED(), true)) {
				continue;
			}

			$href = Route::scoped($row["href"], $workspace);
			$out[] = [
				"title" => $row["title"],
				"href" => Host::base() . ($href === "/" ? "/" : $href),
				"active" => self::active($row["href"], $path),
			];
		}

		return $out;
	}

	/**
	 * items is the top block as one user sees it: the modules that enabled a
	 * row, in the table's order, less the hidden rows and the rows whose rule
	 * the user lacks. A module that enabled none is served and not listed.
	 */
	function items($access, $path) {
		$settings = self::settings($access);
		$out = [];
		$projects = null;
		$dashboard = -1;

		foreach (self::listing($this->modules, $this->all()) as $row) {
			if ($row["hidden"] || !self::ready($row["needs"]) || !self::sees($row["rule"], $access, $settings)) {
				continue;
			}

			$link = $row["link"];
			$base = Host::base();
			$target = $link;

			if ($base !== "" && strpos($target, $base) === 0) {
				$target = substr($target, strlen($base));
			}

			$target = Route::unscoped($target);

			// A page in no workspace lists none of its pages; Ask is one too.
			if ($this->workspace === "" && in_array($target, self::SCOPED(), true)) {
				continue;
			}

			// The instance page is the index's alone: a workspace page carries
			// the settings of its workspace, and a user page its own.
			if ($target === "/settings" && $this->workspace !== "" && $path !== "/") {
				$link = $base . "/w/" . $this->workspace . "/settings";
			}

			if ($target === "/f") {
				$link = $base . Route::folderHref($this->workspace, []);
			}

			$item = [
				"title" => $row["title"],
				"href" => $link,
				"icon" => $row["icon"],
				"active" => self::active($row["href"], $path),
				"flows" => $row["href"] === "/workflows",
				"pulse" => $row["href"] === "/threads",
			];

			if ($target === "/f") {
				$projects = $item;
				continue;
			}

			if ($row["href"] === "/") {
				$dashboard = count($out);
			}

			$out[] = $item;
		}

		if ($projects !== null) {
			array_splice($out, $dashboard >= 0 ? $dashboard + 1 : 0, 0, [$projects]);
		}

		return $out;
	}

	/** seed writes the module rows the table does not hold yet. */
	function seed() {
		$items = $this->all();
		$known = [];

		foreach ($items as $item) {
			$known[$item->getHref()] = true;
		}

		$rows = [];

		foreach (self::listing($this->modules, $items) as $row) {
			if (isset($known[$row["href"]])) {
				continue;
			}

			$row["kind"] = self::kind($row["href"]);
			$rows[] = $row;
		}

		$this->store->ensure($rows);
	}

	/**
	 * rows are the rows of the Sidebar settings table: every module that
	 * enabled a row, the hidden ones too, because this is the page that
	 * unhides one, in the order the table holds.
	 */
	function rows($items) {
		$out = [];

		foreach (self::listing($this->modules, $items) as $row) {
			$row["kind"] = self::kind($row["href"]);
			unset($row["position"], $row["order"]);
			$out[] = $row;
		}

		return $out;
	}

	/**
	 * listing pairs the modules that enabled a row with the saved row of
	 * their link: the order and the hidden flag are the table's, the title,
	 * icon and rule are the module's own. A module that enabled
	 * no row, and a second module of a link already listed, are left out.
	 */
	static function listing($modules, $items) {
		$saved = [];

		foreach ($items as $item) {
			$saved[$item->getHref()] = $item;
		}

		$seen = [];
		$out = [];

		foreach ($modules as $index => $module) {
			$href = $module->getSideBarHref();

			if (!$module->getSidebar() || $href === "" || isset($seen[$href])) {
				continue;
			}

			$seen[$href] = true;
			$row = isset($saved[$href]) ? $saved[$href] : null;
			$out[] = [
				"href" => $href,
				"link" => self::link($href),
				"title" => $module->getTitle(),
				"icon" => self::icon($module->getIcon()),
				"rule" => $module->getSideBarRule(),
				"needs" => $module->getSideBarNeeds(),
				"hidden" => $row !== null && $row->getHidden(),
				"position" => $row === null ? 1000 + $index : $row->getPosition(),
				"order" => $index,
			];
		}

		usort($out, function($a, $b) {
			if ($a["position"] === $b["position"]) {
				return $a["order"] - $b["order"];
			}

			return $a["position"] - $b["position"];
		});

		return $out;
	}

	/**
	 * kind says where a link opens: a module's own page under /m is another
	 * application, and any other link is a page of this one.
	 */
	static function kind($href) {
		return strpos($href, "/m/") === 0 ? self::MODULE() : self::VIEW();
	}

	/**
	 * link is a row's whole link, the prefix in it where the prefix applies.
	 *
	 * A module's page is another application on the same instance, mounted at
	 * /m/<vendor>/<name> and not under this one, so the prefix is this
	 * application's own rows alone. Every other link a template writes is
	 * {base} and a path, because every other link is a page of this one.
	 */
	static function link($href) {
		if (self::kind($href) === self::MODULE()) {
			return $href;
		}

		return Route::href($href);
	}

	/**
	 * active reports whether a row is the page being read: the dashboard on
	 * its own path alone, every other row on anything under it, so
	 * /settings/keys lights Settings and / does not light everything.
	 */
	static function active($href, $path) {
		$path = Route::unscoped($path);

		if ($href === "/") {
			return $path === "/";
		}

		return $path === $href || strpos($path, $href . "/") === 0;
	}

	/**
	 * sees reports whether a user may see a row. An empty rule is a row
	 * everyone signed in sees, and SETTINGS is the one value that is not a
	 * permission path.
	 */
	static function sees($rule, $access, $settings) {
		if ($rule === "") {
			return true;
		}

		if ($rule === self::SETTINGS()) {
			return $settings;
		}

		return $access !== null && $access->allowed($rule);
	}

	/** ready reports whether the configuration a row waits for is in place. */
	static function ready($needs) {
		if ($needs === "") {
			return true;
		}

		if ($needs === "claude") {
			return Host::claude();
		}

		return self::configured($needs);
	}

	/** configured reports whether the named integration has every required setting. */
	static function configured($id) {
		foreach (Host::integrations() as $service) {
			if ($service["id"] === $id) {
				return $service["configured"];
			}
		}

		return false;
	}

	/** settings reports whether any step of the settings opens for a user. */
	static function settings($access) {
		if ($access === null) {
			return false;
		}

		foreach (["workspace", "project", "key", "secret", "integration", "user"] as $section) {
			if ($access->allowed($section . "/view")) {
				return true;
			}
		}

		return false;
	}

	/**
	 * icon keeps a name to the characters a sprite symbol is named with, so a
	 * value from the database cannot reach the markup as anything else. A
	 * name with nothing left falls back to the dot every list already uses.
	 */
	static function icon($icon) {
		$kept = preg_replace('/[^a-z0-9\-]/', "", strtolower(trim($icon)));

		return $kept === "" ? "box" : $kept;
	}
}
