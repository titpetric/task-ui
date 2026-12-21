<?php

// @route GET /users/{name}/settings

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_user_settings is one user's own settings: the workspace the pages open
// on, the agent and place a prompt starts at, the order of their sidebar and
// the SSH keys their runs get.
//
// Every reader sees their own page and an admin sees another's. Only the
// reader changes their own defaults and sidebar; the keys of another user are
// read where the reader may see keys at all.
class mod_user_settings implements Module {
	/** LEAD is the sentence under the heading. */
	static function LEAD() {
		return "The pages you open on, the agent and folder a prompt starts from, the order of your sidebar and the SSH keys your runs get. These are yours alone: nobody else's pages change.";
	}

	/** OTHER is what the page says under the heading of another user's settings. */
	static function OTHER() {
		return "These are this user's own settings. They change them on their own page; here you read the keys their runs get.";
	}

	/** NEXT is the page a change to a key of this table returns to. */
	static function NEXT() {
		return "/users/";
	}

	function name() {
		return "user";
	}

	function title() {
		return "Profile";
	}

	function icon() {
		return "users";
	}

	function serve() {
		$chrome = new Task\Chrome;
		$view = new Task\View($this, $chrome);
		$name = Task\Route::param("name");
		$users = new Task\User($chrome->db);
		$target = $users->byName($name);

		if ($target === null) {
			$view->missing();

			return;
		}

		$own = $target->getName() === $chrome->name();
		$admin = Task\User::admin($chrome->user);

		if (!$own && !$admin) {
			$view->refused();

			return;
		}

		$title = $own ? "Your settings" : $target->getName() . "'s settings";
		$chrome->heading($title, [
			[
				"text" => $target->getName(),
				"href" => Task\Route::href("/users/" . $target->getName()),
			],
			["text" => "Settings", "href" => ""],
		]);

		$head = new Task\Head($title, $own ? self::LEAD() : self::OTHER());
		$view->page([
			"head" => $head->data(),
			"own" => $own,
			"cancel" => Task\Route::href("/users/" . $target->getName()),
			"defaults" => $own ? $this->defaults($chrome, $target) : null,
			"sidebar" => $own ? $this->sidebar($chrome) : null,
			"keys" => $this->keys($chrome, $target, $own, $admin),
		], "user_settings.tpl");
	}

	/**
	 * defaults is the form that saves what the pages open on and what a prompt
	 * starts as: the workspace, the agent and the folder, each the one stored
	 * or the first the reader may pick.
	 */
	function defaults($chrome, $target) {
		$stored = new Task\Settings\UserSettings($chrome->db);
		$values = $stored->values($target->getId());
		$workspaces = new Task\Workspace($chrome->db);
		$titles = $workspaces->titles();
		$spaces = [];
		$current = isset($values["workspace"]) ? $values["workspace"] : "";

		foreach ($workspaces->all() as $row) {
			$folder = $row->getFolder();

			if (!Task\User::sees($target, $folder)) {
				continue;
			}

			$title = isset($titles[$folder]) ? $titles[$folder] : "";

			$spaces[] = [
				"value" => $folder,
				"label" => $title === "" ? $folder : $folder . " · " . $title,
				"selected" => $folder === $current,
			];
		}

		$agents = [];
		$agent = isset($values["default_agent"]) ? $values["default_agent"] : "";

		foreach ($chrome->users->agents() as $user) {
			$agents[] = [
				"value" => $user->getName(),
				"label" => $user->getName(),
				"selected" => $user->getName() === $agent,
			];
		}

		$places = [];
		$place = isset($values["default_place"]) ? $values["default_place"] : "";

		foreach ($chrome->folders() as $folder) {
			$id = Task\Row::text($folder, "id");
			$places[] = [
				"value" => $id,
				"label" => $id,
				"selected" => $id === $place,
			];
		}

		return [
			"api" => "/api/me/settings",
			"spaces" => $spaces,
			"agents" => $agents,
			"places" => $places,
			"none" => $agent === "",
			"root" => $place === "",
			"system_template" => isset($values["system_template"]) ? $values["system_template"] : "",
			"git_author_name" => isset($values["git_author_name"]) ? $values["git_author_name"] : "",
			"git_author_email" => isset($values["git_author_email"]) ? $values["git_author_email"] : "",
		];
	}

	/**
	 * sidebar is the reader's own sidebar as a table, in the order it lists the
	 * rows, each with its grip and its Show switch.
	 *
	 * Every row is here, the hidden ones too, because this is the page that
	 * unhides one. The form carries data-sidebar, which the script puts to
	 * /api/sidebar and then reloads.
	 */
	function sidebar($chrome) {
		$store = new Task\Sidebar($chrome->db, null, $chrome->user->getId());
		$rows = [];

		foreach ($store->rows($store->all()) as $row) {
			$row["number"] = count($rows) + 1;
			$row["menu"] = self::menu($row)->data();
			$rows[] = $row;
		}

		return ["rows" => $rows];
	}

	/**
	 * keys is the Keys block: the keys added for the user, which their runs
	 * get, and the instance keys linked to them or to their role.
	 */
	function keys($chrome, $target, $own, $admin) {
		if (!$own && !$admin) {
			return null;
		}

		$folder = Task\Key::folder();
		$dir = Task\Row::text($folder, "dir");
		$next = self::NEXT() . $target->getName() . "/settings";
		$id = $target->getId();
		$name = $target->getName();
		$personal = Task\Key::ofUserScope($folder["keys"], $id);
		$linked = Task\Key::mine($folder["keys"], $target);
		$adds = $dir !== "" && ($own || $chrome->allowed("user/edit"));
		$buttons = new Task\Buttons(true);

		if ($adds) {
			$buttons->item("key", "Generate key", ["data-dialog-open" => "key-generate-dialog"]);
			$buttons->item("upload", "Upload key", ["data-dialog-open" => "key-upload-dialog"]);
		}

		return [
			"block" => [
				"title" => "SSH keys",
				"note" => $own ? "added for you, in the agent of every run you start" : "added for " . $name,
				"empty" => count($personal) === 0 ? "No key added for " . ($own ? "you" : $name) . " yet." : "",
				"buttons" => $buttons->data(),
			],
			"rows" => Task\Key::rows($chrome, $personal, $next, "", [
				"id" => $id,
				"name" => $name,
				"own" => $own,
			]),
			"linked" => [
				"title" => "Granted keys",
				"note" => "instance keys linked to " . ($own ? "you or your role" : $name . " or their role"),
				"empty" => count($linked) === 0 ? "No instance key linked yet." : "",
				"buttons" => [],
			],
			"granted" => Task\Key::rows($chrome, $linked, $next),
			"dialogs" => $adds ? Task\Key::userDialogs($id, $name, $dir, $next) : [],
		];
	}

	/**
	 * menu is a row's actions: the link and the kind on top, then the two ways
	 * to move it without a pointer.
	 */
	static function menu($row) {
		$menu = new Task\Menu("Actions on " . $row["title"]);
		$menu->detail("Link", $row["href"], true);
		$menu->detail("Kind", $row["kind"]);
		$menu->item("up", "Move up", ["data-row-move" => "up"]);
		$menu->item("down", "Move down", ["data-row-move" => "down"]);

		return $menu;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_user_settings;
	$mod->serve();
}
