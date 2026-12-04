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

	/** current is the folder of the workspace the page belongs to, "" without one. */
	function current($here = "") {
		$asked = self::asked();

		if ($asked !== "" && $this->row($asked) !== null) {
			return $asked;
		}

		if ($here !== "" && $this->row($here) !== null) {
			return $here;
		}

		if ($this->user !== null && $this->user->getId() !== "") {
			$stored = new Settings\UserSettings($this->db);
			$folder = $stored->get($this->user->getId(), "workspace");

			if ($folder !== "" && $this->row($folder) !== null) {
				return $folder;
			}
		}

		$rows = $this->rows();

		return count($rows) === 0 ? "" : $rows[0];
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
