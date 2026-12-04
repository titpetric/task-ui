<?php

namespace Task;

// WorkspaceNav is the workspace the reader is in: the folder a /w/ path
// names, else the folder page's workspace, else the reader's stored
// choice, else the first workspace they may see.
class WorkspaceNav {
	/** SEGMENT is the path segment a workspace's pages sit under. */
	const SEGMENT = "w";

	var $db;
	var $user;
	var $rows = null;

	function __construct($db = null, $user = null) {
		$this->db = $db === null ? DB::reader() : $db;
		$this->user = $user;
	}

	/** asked is the workspace folder a /w/ path names, "" where it names none. */
	static function asked() {
		$segments = Route::segments();

		if (count($segments) >= 2 && $segments[0] === self::SEGMENT) {
			return $segments[1];
		}

		return "";
	}

	/**
	 * current is the folder of the workspace the page belongs to, "" for the
	 * instance's own pages and for a page in no workspace at all.
	 *
	 * A /w/ path names its workspace, and a folder page names the workspace
	 * its first segment is: the root's own pages are what neither names.
	 */
	function current($here = "", $folders = []) {
		$asked = self::asked();

		// The root is no /w/ workspace: its pages carry no prefix, and a path
		// that spells it under /w/ names one that is not there.
		if ($asked === Route::INTERNAL || $asked === Route::LEGACY) {
			return "";
		}

		if ($asked !== "" && $this->row($asked) !== null) {
			return $asked;
		}

		if ($here !== "" && $here !== Route::INTERNAL && $this->row($here) !== null) {
			return $here;
		}

		// The index opens on the reader's workspace, so its links are that
		// workspace's pages; a folder page outside one still opens on the root.
		if (Route::path() === "") {
			$stored = $this->stored();

			if ($stored !== "" && (count($folders) === 0 || self::holds($folders, $stored))) {
				return $stored;
			}

			foreach ($this->rows() as $folder) {
				if ($folder === Route::INTERNAL || $folder === Route::LEGACY) {
					continue;
				}

				if (count($folders) === 0 || self::holds($folders, $folder)) {
					return $folder;
				}
			}

			return "";
		}

		return "";
	}

	/** holds reports whether the catalogue has a folder in a workspace. */
	static function holds($folders, $workspace) {
		foreach ($folders as $folder) {
			$id = Row::text($folder, "id");

			if ($id === $workspace || strpos($id, $workspace . "/") === 0) {
				return true;
			}
		}

		return false;
	}

	/** stored is the workspace the reader's pages open on, "" when they chose none they may see. */
	function stored() {
		if ($this->user === null || $this->user->getId() === "") {
			return "";
		}

		$settings = new Settings\UserSettings($this->db);
		$folder = $settings->get($this->user->getId(), "workspace");

		if ($folder === Route::INTERNAL || $folder === Route::LEGACY) {
			return "";
		}

		return $this->row($folder) === null ? "" : $folder;
	}

	/** remember writes the reader's choice of workspace. */
	function remember($folder) {
		if ($this->user === null || $this->user->getId() === "" || $folder === "") {
			return false;
		}

		$stored = new Settings\UserSettings($this->db);

		return $stored->remember($this->user->getId(), $folder);
	}

	/** rows is the folder of every workspace the reader may see, the default first. */
	function rows() {
		if ($this->rows !== null) {
			return $this->rows;
		}

		$store = new Workspace($this->db);
		$out = [];

		foreach ($store->all() as $row) {
			$folder = $row->getFolder();

			if (self::visible($this->user, $folder)) {
				$out[] = $folder;
			}
		}

		$this->rows = $out;

		return $out;
	}

	/** id is the row ID of the workspace a folder names, "" for the root. */
	function id($folder) {
		if ($folder === "" || $folder === Route::INTERNAL) {
			return "";
		}

		$row = $this->row($folder);

		return $row === null ? "" : Row::text($row, "id");
	}

	/** row is a workspace the reader may see, null for one that is not or may not be. */
	function row($folder) {
		$store = new Workspace($this->db);
		$row = $store->row($folder);

		if ($row === null || !self::visible($this->user, Row::text($row, "folder"))) {
			return null;
		}

		return $row;
	}

	/**
	 * visible reports whether a user may see a workspace: the folder itself, or
	 * a folder of it, which is what a reader restricted to one project holds.
	 */
	static function visible($user, $folder) {
		if (User::sees($user, $folder)) {
			return true;
		}

		foreach (User::folders($user) as $seen) {
			if (strpos($seen, $folder . "/") === 0) {
				return true;
			}
		}

		return false;
	}
}
