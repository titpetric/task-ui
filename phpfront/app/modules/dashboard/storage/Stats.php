<?php

namespace Task\Dashboard;

// Stats sums the run table for the dashboard: one row per folder, job and
// user that ran in the last seven days, with the day and the week counted.
//
// The sums are SQL and the permission filter is the page's, because the rule
// that hides a run reads three columns and the grouping keeps them.
class Stats {
	/** WINDOW is what a row in either badge window satisfies. */
	var $db;

	/** workspace is the workspace the rows are read in, "" for the instance. */
	var $workspace;

	static function WINDOW() {
		return "started_at IS NOT NULL AND started_at >= datetime('now', '-7 day')";
	}

	function __construct($db = null, $workspace = null) {
		$this->db = $db === null ? \Task\DB::reader() : $db;
		$this->workspace = $workspace === null ? \Task\Scope::workspaceID($this->db) : $workspace;
	}

	/**
	 * totals is one row per folder, job, user and name started in the window:
	 * the runs and the failures of the last day and the last seven.
	 */
	function totals() {
		$where = self::WINDOW();
		$args = [];

		if ($this->workspace !== "") {
			$where .= " AND workspace_id = ?";
			$args[] = $this->workspace;
		}

		$sql = "SELECT folder, job, user_id, user_name, " . "SUM(CASE WHEN started_at >= datetime('now', '-1 day') THEN 1 ELSE 0 END) AS day_runs, " . "SUM(CASE WHEN started_at >= datetime('now', '-1 day') AND state IN ('failed', 'killed') THEN 1 ELSE 0 END) AS day_failed, " . "COUNT(*) AS week_runs, " . "SUM(CASE WHEN state IN ('failed', 'killed') THEN 1 ELSE 0 END) AS week_failed " . "FROM run WHERE " . $where . " GROUP BY folder, job, user_id, user_name";

		$found = \Task\DB::all($this->db, $sql, $args);

		return is_array($found) ? $found : [];
	}

	/** calendar is the day keys of the last days, oldest first, as YYYY-MM-DD in UTC. */
	function calendar($days = 14) {
		$parts = [];

		for ($i = (int)$days - 1; $i >= 0; $i--) {
			$parts[] = "SELECT date('now', '-" . $i . " day') AS day";
		}

		$found = \Task\DB::all($this->db, implode(" UNION ALL ", $parts));
		$out = [];

		if (!is_array($found)) {
			return $out;
		}

		foreach ($found as $row) {
			$out[] = \Task\Row::text($row, "day");
		}

		return $out;
	}

	/** shift is a day key moved by days, as the database counts a calendar. */
	function shift($day, $days) {
		$modifier = ($days < 0 ? "-" : "+") . abs((int)$days) . " day";
		$row = \Task\DB::row($this->db, "SELECT date(?, ?) AS day", [$day, $modifier]);

		return is_array($row) ? \Task\Row::text($row, "day") : $day;
	}

	/**
	 * daily is one row per day, folder, job and user in the window: the runs,
	 * the failures and the last start of each.
	 */
	function daily($days = 14) {
		$where = "started_at IS NOT NULL AND substr(started_at, 1, 10) >= date('now', ?)";
		$args = ["-" . ((int)$days - 1) . " day"];

		if ($this->workspace !== "") {
			$where .= " AND workspace_id = ?";
			$args[] = $this->workspace;
		}

		$sql = "SELECT substr(started_at, 1, 10) AS day, folder, job, user_id, user_name, " . "COUNT(*) AS runs, " . "SUM(CASE WHEN state IN ('failed', 'killed') THEN 1 ELSE 0 END) AS failed, " . "MAX(started_at) AS last_seen " . "FROM run WHERE " . $where . " GROUP BY day, folder, job, user_id, user_name";
		$found = \Task\DB::all($this->db, $sql, $args);

		return is_array($found) ? $found : [];
	}

	/** artifacts is how many artifacts each user wrote in the window, by name. */
	function artifacts($days = 7) {
		$where = "created_at IS NOT NULL AND created_at >= datetime('now', ?)";
		$args = ["-" . (int)$days . " day"];

		if ($this->workspace !== "") {
			$where .= " AND workspace_id = ?";
			$args[] = $this->workspace;
		}

		$sql = "SELECT user_name, COUNT(*) AS files FROM artifact WHERE " . $where . " GROUP BY user_name";
		$found = \Task\DB::all($this->db, $sql, $args);
		$out = [];

		if (!is_array($found)) {
			return $out;
		}

		foreach ($found as $row) {
			$out[\Task\Row::text($row, "user_name")] = (int)\Task\Row::number($row, "files");
		}

		return $out;
	}
}
