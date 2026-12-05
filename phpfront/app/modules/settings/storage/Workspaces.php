<?php

namespace Task\Settings;

// Workspaces reads the workspace table: the folder of every workspace, the
// rows themselves, each title, and the sidebar limit of the ones that set one.
//
// The table is this module's, which draws the Workspaces page. What a
// workspace means to a page - where its home is, which projects are inside it
// - is Task\Workspace.
class Workspaces {
	var $db;

	function __construct($db = null) {
		$this->db = $db === null ? \Task\DB::reader() : $db;
	}

	/** folders is the folder of every workspace, in the sidebar's order. */
	function folders() {
		$out = [];

		foreach ($this->db->get_all("SELECT folder FROM workspace ORDER BY sort, folder") as $row) {
			$out[] = \Task\Row::text($row, "folder");
		}

		return $out;
	}

	/** names is the folder of every workspace, in the sidebar's order. */
	function names() {
		return $this->folders();
	}

	/** all is every workspace row, in the sidebar's order. */
	function all() {
		return \Task\Model\Workspace::rows($this->db->get_all("SELECT * FROM workspace ORDER BY sort, folder"));
	}

	/** row is one workspace row by folder, or null. */
	function row($folder) {
		$row = $this->db->get("SELECT * FROM workspace WHERE folder = ?", $folder);

		return is_array($row) ? $row : null;
	}

	/** titles is the title of every workspace, by folder. */
	function titles() {
		$out = [];

		foreach ($this->db->get_all("SELECT folder, title FROM workspace") as $row) {
			$out[\Task\Row::text($row, "folder")] = \Task\Row::text($row, "title");
		}

		return $out;
	}

	/**
	 * limits is how many projects the sidebar lists for a workspace that
	 * limits them, by folder; a workspace that lists every one is not here.
	 */
	function limits() {
		$out = [];

		foreach ($this->db->get_all("SELECT folder, sidebar_limit FROM workspace WHERE sidebar_limit > 0") as $row) {
			$out[\Task\Row::text($row, "folder")] = \Task\Row::number($row, "sidebar_limit");
		}

		return $out;
	}
}
