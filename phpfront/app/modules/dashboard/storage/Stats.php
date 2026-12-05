<?php

namespace Task\Dashboard;

// Stats sums the run table for the dashboard: one row per folder, job and
// user that ran in the last seven days, with the day and the week counted.
//
// The sums are SQL and the permission filter is the page's, because the rule
// that hides a run reads three columns and the grouping keeps them.
class Stats {
	/** WINDOW is what a row in either badge window satisfies. */
	const WINDOW = "started_at IS NOT NULL AND started_at >= datetime('now', '-7 day')";

	var $db;

	/** workspace is the workspace the rows are read in, "" for the instance. */
	var $workspace;

	function __construct($db = null, $workspace = null) {
		$this->db = $db === null ? \Task\DB::reader() : $db;
		$this->workspace = $workspace === null ? \Task\Scope::workspaceID($this->db) : $workspace;
	}

	/**
	 * totals is one row per folder, job, user and name started in the window:
	 * the runs and the failures of the last day and the last seven.
	 */
	function totals() {
		$where = self::WINDOW;
		$args = [];

		if ($this->workspace !== "") {
			$where .= " AND workspace_id = ?";
			$args[] = $this->workspace;
		}

		$sql = "SELECT folder, job, user_id, user_name, " . "SUM(CASE WHEN started_at >= datetime('now', '-1 day') THEN 1 ELSE 0 END) AS day_runs, " . "SUM(CASE WHEN started_at >= datetime('now', '-1 day') AND state IN ('failed', 'killed') THEN 1 ELSE 0 END) AS day_failed, " . "COUNT(*) AS week_runs, " . "SUM(CASE WHEN state IN ('failed', 'killed') THEN 1 ELSE 0 END) AS week_failed " . "FROM run WHERE " . $where . " GROUP BY folder, job, user_id, user_name";

		$found = \Task\DB::all($this->db, $sql, $args);

		return is_array($found) ? $found : [];
	}
}
