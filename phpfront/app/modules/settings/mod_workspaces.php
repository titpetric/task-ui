<?php

// @route GET /settings/workspaces

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_workspaces is the directories under the root: a row per workspace with
// its home repository, how many projects sit under its src and how many
// variables reach it.
//
// The page reads and does not write. Move up and Move down put the order to
// the API, Delete removes a workspace through it, and Import opens the dialog
// that posts a bundle; each gates the change again.
class mod_workspaces implements Module {
	/** LEAD is the sentence under the heading, as HTML: it names the directories. */
	const LEAD = "The root is the instance's own workspace: its projects are listed above, and it is not a row here. Every other workspace is a directory under the root, each with a home, the <code>HOME</code> of the workspace's runs and a checkout of its home repository when it has one, and its projects side by side under <code>src/</code>. The folder name is the projects' namespace.";

	/** BLOCKED is what the Secrets count says a delete waits for. */
	const BLOCKED = "delete them before deleting the workspace";

	/** RELOAD is where Delete goes: the page it is read on, read again. */
	const RELOAD = "reload";

	function name() {
		return "settings";
	}

	function title() {
		return "Settings";
	}

	function icon() {
		return "settings";
	}

	function tables() {
		return ["workspace", "project", "secret"];
	}

	function serve() {
		$chrome = new Task\Chrome;
		$view = new Task\View($this, $chrome);

		if (!$chrome->allowed("workspace/view")) {
			$view->refused();

			return;
		}

		$chrome->heading(Task\Setup::WORKSPACES, [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::WORKSPACES, "href" => ""],
		]);

		$workspaces = new Task\Workspace($chrome->db);
		$rows = $workspaces->all();
		$named = $workspaces->folders();
		$entries = Task\Host::entries($workspaces->names());
		$projects = new Task\Project($chrome->db);
		$secrets = new Task\Secret($chrome->db);
		$nested = Task\Workspace::nested($entries, $projects->folders(), $named);
		$counts = Task\Workspace::counts($secrets->scopes(), $named);
		$homes = Task\Workspace::homes($rows);
		$inside = Task\Workspace::inside($entries, Task\Route::INTERNAL, $named);
		$spaces = Task\Host::spaces($this->dirs($inside));
		$instance = Task\Host::instance(false);
		$root = $this->root($rows);
		$keyfolder = Task\Key::folder();
		$keydir = Task\Row::text($keyfolder, "dir");
		$keys = $root === null ? [] : Task\Key::ofWorkspace($keyfolder["keys"], Task\Row::text($root, "id"));
		$edit = $chrome->allowed("workspace/edit");
		$steps = Task\Setup::steps($chrome, Task\Setup::WORKSPACES);
		$admin = Task\User::admin($chrome->user);
		$view->page([
			"head" => $this->head($admin),
			"projects" => $this->rootProjects($chrome, $inside),
			"table" => Task\Project::table($chrome, $inside, $spaces, self::RELOAD, true),
			"keys" => $root === null || $keydir === "" ? [] : $this->keys($chrome, $keys, Task\Workspace::PAGE, Task\Route::INTERNAL, $edit),
			"secrets" => [
				"href" => Task\Workspace::secretsHref(Task\Route::INTERNAL),
				"count" => isset($counts[Task\Route::INTERNAL]) ? $counts[Task\Route::INTERNAL] : 0,
			],
			"dialogs" => $root === null || !$edit || $keydir === "" ? [] : Task\Key::wsDialogs(Task\Route::INTERNAL, $keydir, Task\Workspace::PAGE),
			"rows" => $this->rows($chrome, $rows, $nested, $counts, $homes, $named),
			"root" => Task\Row::text($instance, "root"),
			"imports" => $admin,
			"trail" => Task\Setup::trail($steps),
		], "workspaces.tpl");
	}

	/**
	 * head is the page head: the heading, the lead, Import for an admin and Add
	 * workspace.
	 *
	 * Import is an admin's alone because a bundle carries the secrets and the
	 * SSH keys of the workspace that was exported, which this instance would
	 * then hold.
	 */
	function head($admin) {
		$buttons = new Task\Buttons;
		$head = new Task\Head(Task\Setup::WORKSPACES, self::LEAD);
		$buttons->when($admin, "upload", "Import", ["data-dialog-open" => "import-dialog"]);
		$buttons->primary("plus", "Add workspace", ["href" => Task\Route::href(Task\Workspace::PAGE . "/new")]);
		$head->buttons($buttons->data());

		return $head->data();
	}

	/** dirs is the directory of each entry, which the measure of them is asked for. */
	function dirs($entries) {
		$out = [];

		foreach ($entries as $entry) {
			$out[] = Task\Row::text($entry, "dir");
		}

		return $out;
	}

	/** root is the default workspace's row, null on an instance that has none. */
	function root($rows) {
		foreach ($rows as $row) {
			if ($row->getFolder() === Task\Route::INTERNAL) {
				return $row;
			}
		}

		return null;
	}

	/**
	 * keys is the root's Keys block: the SSH keys of its runs and the two items
	 * that add one, which are the reader's where they may edit the workspace.
	 */
	function keys($chrome, $keys, $here, $folder, $adds) {
		$buttons = new Task\Buttons(true);
		$found = count($keys);
		$buttons->when($adds, "upload", "Upload key", ["data-dialog-open" => "key-upload-dialog"]);
		$buttons->when($adds, "key", "Generate key", ["data-dialog-open" => "key-generate-dialog"]);

		return [
			"block" => [
				"title" => "SSH keys",
				"note" => "SSH keys the root's runs get",
				"empty" => $found === 0 ? "No keys added." : "",
				"buttons" => $buttons->data(),
			],
			"rows" => Task\Key::rows($chrome, $keys, $here, $folder),
		];
	}

	/**
	 * rootProjects is the Projects block of the root, which is the instance's
	 * own workspace: the projects at the top of the root and the one Add project.
	 */
	function rootProjects($chrome, $inside) {
		$buttons = new Task\Buttons(true);
		$empty = count($inside) === 0 ? "No projects at the root yet." : "";
		$buttons->when($chrome->allowed("project/edit"), "plus", "Add project", ["href" => Task\Project::newHref(Task\Route::INTERNAL)]);
		$sync = $chrome->allowed("integration/edit") && Task\Sidebar::configured("forgejo");
		$buttons->when($sync, "rotate", "Sync", [
			"data-run" => "",
			"data-folder" => Task\Route::INTERNAL,
			"data-job" => "@forgejo-sync",
			"data-title" => Task\Route::INTERNAL . " / forgejo-sync",
		]);

		return [
			"title" => "Root projects",
			"note" => "at the root, outside every named workspace",
			"empty" => $empty,
			"buttons" => $buttons->data(),
		];
	}

	/**
	 * rows is a row per workspace, in the order the settings list them: the
	 * default one first and the named ones in the sidebar's order.
	 *
	 * first is the row Move up stops at and last the row Move down stops at:
	 * the default workspace does not move at all, so the named ones start one
	 * further down where a row of it is first.
	 */
	function rows($chrome, $rows, $nested, $counts, $homes, $named) {
		$last = count($rows);
		$first = 0;
		$out = [];

		if ($last > 0 && $rows[0]->getFolder() === Task\Route::INTERNAL) {
			$last--;
		}

		foreach ($rows as $at => $row) {
			// internal is the root, which the instance runs without a row for.
			if ($row->getFolder() === Task\Route::INTERNAL) {
				continue;
			}

			$out[] = $this->row($chrome, $row, $nested, $counts, $homes, $named, $at, $first, $last);
		}

		return $out;
	}

	/** row is one workspace: the cells the table draws and the menu beside them. */
	function row($chrome, $row, $nested, $counts, $homes, $named, $at, $first, $last) {
		$folder = $row->getFolder();
		$ids = isset($nested[$folder]) ? $nested[$folder] : [];
		$found = isset($counts[$folder]) ? $counts[$folder] : 0;
		$links = $this->links($folder, $named);
		$menu = $this->menu($chrome, $folder, $ids, $found, $links, $at, $first, $last);

		return [
			"folder" => $folder,
			"href" => $links["href"],
			"edit" => $links["edit"],
			"variables" => $links["secrets"],
			"title" => $row->getTitle(),
			"description" => $row->getDescription(),
			"home" => isset($homes[$folder]) ? $homes[$folder] : "",
			"projects" => count($ids),
			"names" => implode(", ", $ids),
			"secrets" => $found,
			"blocked" => self::BLOCKED,
			"menu" => $menu->data(),
		];
	}

	/**
	 * links are the pages of one workspace: its folder, its settings, its SSH
	 * keys and the variables that reach it.
	 */
	function links($folder, $named) {
		return [
			"href" => Task\Route::href(Task\Route::folderHref($folder, $named)),
			"edit" => Task\Workspace::pageHref($folder),
			"keys" => Task\Workspace::keysHref($folder),
			"secrets" => Task\Workspace::secretsHref($folder),
		];
	}

	/**
	 * menu is a row's actions: the pages of the workspace, where it sits in the
	 * order, and the Delete that removes it.
	 *
	 * The default workspace does not move: its projects are the root's and the
	 * order is of the named ones. A workspace that holds variables is not
	 * deleted either, and the item says so and opens them instead: nothing here
	 * removes somebody's credential as a side effect of removing a directory.
	 */
	function menu($chrome, $folder, $ids, $found, $links, $at, $first, $last) {
		$menu = new Task\Menu("Actions on " . $folder);
		$default = $folder === Task\Route::INTERNAL;
		$deletes = $chrome->allowed("workspace/delete");
		$menu->item("folder-open", "Open", ["href" => $links["href"]]);
		$menu->item("edit", "Edit workspace", ["href" => $links["edit"]]);
		$menu->when($chrome->allowed("workspace/view"), "key", "SSH keys", ["href" => $links["keys"]]);
		$menu->when($chrome->allowed("secret/view"), "secret", "Secrets", ["href" => $links["secrets"]]);
		$menu->sep();
		$menu->when(!$default && $at !== $first, "up", "Move up", ["data-workspace-move" => "up", "data-folder" => $folder]);
		$menu->when(!$default && $at + 1 !== $last, "down", "Move down", ["data-workspace-move" => "down", "data-folder" => $folder]);
		$menu->when($deletes && $found > 0, "secret", Task\Workspace::blocked($found), ["href" => $links["secrets"]]);
		$menu->whenDanger($deletes && $found === 0, "trash", "Delete", [
			"data-delete" => "/api/workspaces/" . $folder,
			"data-confirm" => Task\Workspace::confirm($folder, $ids),
			"data-confirm-ok" => "Delete",
			"data-next" => self::RELOAD,
		]);

		return $menu;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_workspaces;
	$mod->serve();
}
