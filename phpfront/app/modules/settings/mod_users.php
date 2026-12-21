<?php

// @route GET /settings/users

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_users is who may sign in: a row per user with the role they act with,
// their flags and when they were added.
//
// The page reads and does not write. Add user opens the form, and Delete in a
// row's menu puts to the API, which gates the change again.
class mod_users implements Module {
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

		if (!$chrome->allowed("user/view")) {
			$view->refused();

			return;
		}

		$chrome->heading(Task\Setup::USERS(), [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::USERS(), "href" => ""],
		]);

		$instance = Task\Host::instance(false);
		$adds = Task\Row::text($instance, "htpasswd") !== "";
		$users = new Task\User($chrome->db);
		$steps = Task\Setup::steps($chrome, Task\Setup::USERS());
		$rows = [];

		foreach ($users->all() as $user) {
			$rows[] = $this->row($chrome, $user, $adds);
		}

		$view->page([
			"head" => $this->head($adds),
			"rows" => $rows,
			"trail" => Task\Setup::trail($steps),
		], "users.tpl");
	}

	/** head is the page head: the heading, the lead and Add user. */
	function head($adds) {
		$buttons = new Task\Buttons;
		$head = new Task\Head(Task\Setup::USERS());

		if ($adds) {
			$buttons->primary("plus", "Add user", ["href" => Task\Route::href("/settings/users/new")]);
		}

		$head->buttons($buttons->data());

		return $head->data();
	}

	/** row is one user: the cells the table draws and the menu beside them. */
	function row($chrome, $user, $adds) {
		$name = $user->getName();
		$role = Task\User::role($user);
		$created = $user->getCreatedAt();
		$menu = $this->menu($chrome, $user, $adds);

		return [
			"name" => $name,
			"href" => Task\Route::href("/users/" . $name),
			"avatar" => Task\Who::avatar($name, $role),
			"role" => $role,
			"admin" => Task\User::admin($user),
			"roleHref" => Task\Route::href("/settings/permissions#role-" . $role),
			"mcp" => $user->getMcp(),
			"reply" => $user->getAgentReply(),
			"ago" => Task\Clock::ago($created),
			"at" => Task\Clock::read($created),
			"menu" => $menu->data(),
		];
	}

	/**
	 * menu is a row's actions: the pages of the user, the runs they started,
	 * and the Delete that takes them out of the password file.
	 *
	 * Delete is there for a reader who may remove a user, on an instance with a
	 * password file to remove them from, and never on an admin's row or the
	 * reader's own.
	 */
	function menu($chrome, $user, $adds) {
		$name = $user->getName();
		$id = $user->getId();
		$reader = $chrome->user;
		$drops = $adds && $chrome->allowed("user/delete") && !Task\User::admin($user);
		$menu = new Task\Menu("Actions on " . $name);
		$menu->item("edit", "Edit", ["href" => Task\Route::href("/users/" . $name . "/edit")]);
		$menu->item("users", "Profile", ["href" => Task\Route::href("/users/" . $name)]);
		$menu->item("list", "Runs by this user", ["href" => Task\Route::href("/runs?user=" . Task\Route::queryEscape($name))]);
		$menu->whenDanger($drops && $reader !== null && $reader->getId() !== $id, "trash", "Delete", [
			"data-delete" => "/api/users/" . $id,
			"data-confirm" => "Delete the user " . $name . "? This ends their sessions and tokens right away. Their runs, notes and history keep the name.",
			"data-confirm-ok" => "Delete",
			"data-next" => "/settings/users?notice=User+deleted",
		]);

		return $menu;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_users;
	$mod->serve();
}
