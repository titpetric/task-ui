<?php

namespace Task\Settings;

// UserSettings reads and writes one user's own values, a value by name:
// the workspace the pages open on, the agent a prompt starts as and the
// voice a dictation uses.
class UserSettings {
	var $db;

	function __construct($db = null) {
		$this->db = $db === null ? \Task\DB::writer() : $db;
	}

	/** values is every value the user set, keyed by name. */
	function values($userID) {
		$out = [];

		foreach ($this->db->get_all("SELECT name, value FROM user_setting WHERE user_id = ? ORDER BY name", $userID) as $row) {
			$out[\Task\Row::text($row, "name")] = \Task\Row::text($row, "value");
		}

		return $out;
	}

	/** get is one value of the user's, $fallback where the user set none. */
	function get($userID, $name, $fallback = "") {
		$row = $this->db->get("SELECT value FROM user_setting WHERE user_id = ? AND name = ?", $userID, $name);

		return is_array($row) ? \Task\Row::text($row, "value") : $fallback;
	}

	/** set writes one value of the user's. */
	function set($userID, $name, $value) {
		if ($userID === "") {
			return false;
		}

		$this->db->query("INSERT INTO user_setting (user_id, name, value, updated_at) VALUES (?, ?, ?, ?) ON CONFLICT(user_id, name) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at", $userID, $name, (string)$value, \Task\Clock::stamp());

		return true;
	}

	/** remember writes the workspace the user's pages open on. */
	function remember($userID, $workspace) {
		return $this->set($userID, "workspace", $workspace);
	}
}
