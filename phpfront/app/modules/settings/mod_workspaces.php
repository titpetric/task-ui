<?php

// @route GET /settings/workspaces

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_workspaces is the directories under the root: a row per workspace with
// its home repository, how many projects sit under its tree and how many
// variables reach it.
//
// The page reads and does not write. Move up and Move down put the order to
// the API, Delete removes a workspace through it, and Import opens the dialog
// that posts a bundle; each gates the change again.
class mod_workspaces implements Module {
	/** LEAD is the sentence under the heading, as HTML: it names the directories. */
	static function LEAD() {
		return "Every workspace is a directory under the root, with <code>agent-data/</code>, the <code>HOME</code> of the workspace's runs and its home repository, and its projects side by side under <code>repo/</code>. The folder name is the projects' namespace.";
	}

	/** BLOCKED is what the Secrets count says a delete waits for. */
	static function BLOCKED() {
		return "delete them before deleting the workspace";
	}

	/** RELOAD is where Delete goes: the page it is read on, read again. */
	static function RELOAD() {
		return "reload";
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

		if (!$chrome->allowed("workspace/view")) {
			$view->refused();

			return;
		}

		$chrome->heading(Task\Setup::WORKSPACES(), [
			["text" => "Settings", "href" => "/settings"],
			["text" => Task\Setup::WORKSPACES(), "href" => ""],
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
		$inside = Task\Workspace::inside($entries, Task\Route::INTERNAL(), $named);
		$inside = Task\Project::withMissing($inside, $projects->folders(), Task\Route::INTERNAL(), $named);
		$spaces = Task\Host::spaces($this->dirs($inside));
		$steps = Task\Setup::steps($chrome, Task\Setup::WORKSPACES());
		$admin = Task\User::admin($chrome->user);
		$rootProjects = null;

		if (count($inside) > 0) {
			$rootProjects = [
				"block" => $this->rootBlock($chrome, $inside),
				"table" => Task\Project::table($chrome, $inside, $spaces, self::RELOAD(), true),
			];
		}

		$view->page([
			"head" => $this->head($admin),
			"projects" => $rootProjects,
			"rows" => $this->rows($chrome, $rows, $nested, $counts, $homes, $named),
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
		$head = new Task\Head(Task\Setup::WORKSPACES(), self::LEAD());
		$buttons->when($admin, "upload", "Import", ["data-dialog-open" => "import-dialog"]);
		$buttons->primary("plus", "Add workspace", ["href" => Task\Route::href(Task\Workspace::PAGE() . "/new")]);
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

	/** rootBlock is the head of the root workspace's Projects block. */
	function rootBlock($chrome, $inside) {
		$buttons = new Task\Buttons(true);
		$buttons->when($chrome->allowed("project/edit"), "plus", "Add project", ["href" => Task\Project::newHref(Task\Route::INTERNAL())]);
		$sync = $chrome->allowed("integration/edit") && Task\Sidebar::configured("forgejo");
		$buttons->when($sync, "rotate", "Sync", [
			"data-run" => "",
			"data-folder" => Task\Route::INTERNAL(),
			"data-job" => "@forgejo-sync",
			"data-title" => Task\Route::INTERNAL() . " / forgejo-sync",
		]);

		return [
			"title" => "Root projects",
			"note" => "in repo/ at the root",
			"empty" => count($inside) === 0 ? "No projects at the root yet." : "",
			"buttons" => $buttons->data(),
		];
	}

	/** rows is a row per workspace, in the sidebar's order. */
	function rows($chrome, $rows, $nested, $counts, $homes, $named) {
		$last = count($rows);
		$first = 0;
		$out = [];

		foreach ($rows as $at => $row) {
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
			"blocked" => self::BLOCKED(),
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
		$default = $folder === Task\Route::INTERNAL();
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
			"data-next" => self::RELOAD(),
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
