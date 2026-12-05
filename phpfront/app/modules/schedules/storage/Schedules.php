<?php

namespace Task\Schedules;

// Schedules reads the schedule table: every schedule, the ones of a folder and
// the ones of a workflow.
//
// The table is this module's. What a row of it means to a page - whether it is
// on, what it starts, the cells a table draws - is Task\Schedule.
//
// Nothing here writes. The schedules page is read only and its forms call
// /api/schedules from the browser, so Create, Update, Delete and Due stay in
// storage/schedule_storage.go.
class Schedules {
	var $db;

	/** workspace is the workspace the rows are read in, "" for the instance. */
	var $workspace;

	function __construct($db = null, $workspace = null) {
		$this->db = $db === null ? \Task\DB::reader() : $db;
		$this->workspace = $workspace === null ? \Task\Scope::workspaceID($this->db) : $workspace;
	}

	/** scope narrows a query by the workspace, at the keyword the caller is at. */
	function scope($keyword) {
		if ($this->workspace === "") {
			return ["", []];
		}

		return [" " . $keyword . " workspace_id = ?", [$this->workspace]];
	}

	/** all is every schedule of the workspace, by folder and job. */
	function all() {
		list($where, $args) = $this->scope("WHERE");

		return \Task\Model\Schedule::rows(\Task\DB::all($this->db, "SELECT * FROM schedule" . $where . " ORDER BY folder, job, id", $args));
	}

	/**
	 * byFolder is the schedules of one folder, by job: the page of a folder
	 * counts them and the page of a job lists its own.
	 *
	 * A schedule of a workflow names no folder, so this is the schedules of
	 * jobs and of hosts and nothing else.
	 */
	function byFolder($folder) {
		list($where, $args) = $this->scope("AND");

		return \Task\Model\Schedule::rows(\Task\DB::all($this->db, "SELECT * FROM schedule WHERE folder = ?" . $where . " ORDER BY job, id", array_merge([$folder], $args)));
	}

	/** byWorkflow is the schedules of one workflow, by ID. */
	function byWorkflow($id) {
		list($where, $args) = $this->scope("AND");

		return \Task\Model\Schedule::rows(\Task\DB::all($this->db, "SELECT * FROM schedule WHERE workflow_id = ?" . $where . " ORDER BY id", array_merge([$id], $args)));
	}

	/**
	 * refs is the schedules a folder and the folders inside it name, each said
	 * as its kind, its folder and its name: what a move of the project leaves
	 * where it was.
	 *
	 * An ID may hold the underscore LIKE matches any character with, so the
	 * match is on the ID itself or on the ID and a slash as a prefix.
	 */
	function refs($id) {
		$prefix = $id . "/";

		return $this->db->get_all("SELECT 'schedule' AS kind, folder, job AS name FROM schedule WHERE folder = ? OR substr(folder, 1, ?) = ? ORDER BY folder, job", $id, strlen($prefix), $prefix);
	}

	/** get is one schedule by ID, or null. */
	function get($id) {
		list($where, $args) = $this->scope("AND");
		$row = \Task\DB::row($this->db, "SELECT * FROM schedule WHERE id = ?" . $where, array_merge([$id], $args));

		if (!is_array($row)) {
			return null;
		}

		return new \Task\Model\Schedule($row);
	}
}
