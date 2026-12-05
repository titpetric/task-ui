<?php

namespace Task\Workflows;

// Workflows reads the workflow table and its steps: every workflow by name,
// one by ID, the steps of one in order, and the workflows a step of one runs.
//
// The table is this module's. What a page asks of a workflow - who its runs
// run as, whether the reader may start it, which step stops them - is
// Task\Workflow, which asks here for the rows.
//
// Nothing here writes. Every form of the workflow pages calls /api/workflows
// from the browser, so Create, Update and Delete stay in
// storage/workflow_storage.go.
class Workflows {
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

	/** all is every workflow of the workspace, by name. */
	function all() {
		list($where, $args) = $this->scope("WHERE");

		return \Task\Model\Workflow::rows(\Task\DB::all($this->db, "SELECT * FROM workflow" . $where . " ORDER BY name COLLATE NOCASE, id", $args));
	}

	/** get is one workflow of the workspace by ID, or null. */
	function get($id) {
		if ($id === "") {
			return null;
		}

		list($where, $args) = $this->scope("AND");
		$row = \Task\DB::row($this->db, "SELECT * FROM workflow WHERE id = ?" . $where, array_merge([$id], $args));

		if (!is_array($row)) {
			return null;
		}

		return new \Task\Model\Workflow($row);
	}

	/** steps is a workflow's step rows, in order. */
	function steps($id) {
		if ($id === "") {
			return [];
		}

		return \Task\Model\WorkflowStep::rows($this->db->get_all("SELECT * FROM workflow_step WHERE workflow_id = ? ORDER BY position", $id));
	}

	/** refs is the workflows the steps of one run, in order. */
	function refs($id) {
		$rows = $this->db->get_all("SELECT workflow_ref FROM workflow_step WHERE workflow_id = ? AND workflow_ref != '' ORDER BY position", $id);
		$out = [];

		if (!is_array($rows)) {
			return $out;
		}

		foreach ($rows as $row) {
			$out[] = \Task\Row::text($row, "workflow_ref");
		}

		return $out;
	}

	/**
	 * stepsIn is the workflow steps a folder and the folders inside it name,
	 * each said as its kind, its folder and the workflow it belongs to: what a
	 * move of the project leaves where it was.
	 *
	 * An ID may hold the underscore LIKE matches any character with, so the
	 * match is on the ID itself or on the ID and a slash as a prefix.
	 */
	function stepsIn($id) {
		$prefix = $id . "/";
		$sql = "SELECT 'workflow_step' AS kind, s.folder AS folder, w.name || ': ' || s.job AS name FROM workflow_step s JOIN workflow w ON w.id = s.workflow_id WHERE s.folder = ? OR substr(s.folder, 1, ?) = ? ORDER BY s.folder, name";

		return $this->db->get_all($sql, $id, strlen($prefix), $prefix);
	}

	/** allSteps is every workflow's steps, in position order, by workflow ID. */
	function allSteps() {
		list($where, $args) = $this->scope("WHERE");
		$out = [];

		foreach (\Task\Model\WorkflowStep::rows(\Task\DB::all($this->db, "SELECT s.* FROM workflow_step s JOIN workflow w ON w.id = s.workflow_id" . str_replace("workspace_id", "w.workspace_id", $where) . " ORDER BY s.workflow_id, s.position", $args)) as $step) {
			$id = $step->getWorkflowId();

			if (!isset($out[$id])) {
				$out[$id] = [];
			}

			$out[$id][] = $step;
		}

		return $out;
	}

	/**
	 * named is every workflow by ID: its name, the user its runs run as, and
	 * the user row's name where the workflow names one.
	 *
	 * A workflow with no run as user, or one whose user is gone, runs as
	 * whoever starts it, which a schedule names itself.
	 */
	function named() {
		list($where, $args) = $this->scope("WHERE");

		return \Task\DB::all($this->db, "SELECT w.id AS id, w.name AS name, u.name AS run_as FROM workflow w LEFT JOIN user u ON u.id = w.run_as_user_id" . str_replace("workspace_id", "w.workspace_id", $where) . " ORDER BY w.name, w.id", $args);
	}
}
