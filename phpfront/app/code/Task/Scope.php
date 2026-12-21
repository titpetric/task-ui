<?php

namespace Task;

// Scope is the workspace a page reads: the ID its folder names, "" on the
// instance, which reads every workspace.
class Scope {
	/** folder and id are the last workspace resolved, by folder. */
	public static $folder = null;

	public static $id = "";

	/** workspaceID is the ID of the workspace on the page, "" for the instance. */
	static function workspaceID($db = null) {
		$folder = Route::workspace();

		if ($folder === self::$folder) {
			return self::$id;
		}

		self::$folder = $folder;
		self::$id = "";

		if ($folder === "" || $folder === Route::INTERNAL() || $folder === Route::LEGACY()) {
			return "";
		}

		$db = $db === null ? DB::reader() : $db;
		$workspaces = new Settings\Workspaces($db);
		$row = $workspaces->row($folder);

		if (is_array($row)) {
			self::$id = Row::text($row, "id");
		}

		return self::$id;
	}

	/** forget drops the resolved workspace, which a fixture changes. */
	static function forget() {
		self::$folder = null;
		self::$id = "";
	}

	/**
	 * apply narrows a query by the page's workspace, when the page names one.
	 *
	 * The caller adds the returned clause to its WHERE at a keyword of its
	 * own: a query with no WHERE takes "WHERE", the one after another
	 * condition "AND".
	 */
	static function apply($keyword, $column = "workspace_id", $db = null) {
		$id = self::workspaceID($db);

		if ($id === "") {
			return ["", []];
		}

		return [" " . $keyword . " " . $column . " = ?", [$id]];
	}
}
