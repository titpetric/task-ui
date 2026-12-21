<?php

namespace Task\Settings;

// Harnesses reads the harness_def table: the CLI definitions an agent profile runs.
class Harnesses {
	var $db;

	function __construct($db = null) {
		$this->db = $db === null ? \Task\DB::reader() : $db;
	}

	/** all is every harness definition in display order. */
	function all() {
		return \Task\Model\HarnessDef::rows($this->db->get_all("SELECT * FROM harness_def ORDER BY sort, name, id"));
	}

	/** row is one harness definition by ID, or null. */
	function row($id) {
		$row = $this->db->get("SELECT * FROM harness_def WHERE id = ?", $id);

		if (!is_array($row)) {
			return null;
		}

		return new \Task\Model\HarnessDef($row);
	}

	/** enabled is every enabled harness definition in display order. */
	function enabled() {
		return \Task\Model\HarnessDef::rows($this->db->get_all("SELECT * FROM harness_def WHERE enabled = 1 ORDER BY sort, name, id"));
	}

	/** names are the definition names keyed by ID. */
	function names() {
		$out = [];

		foreach ($this->all() as $def) {
			$out[$def->getId()] = $def->getName();
		}

		return $out;
	}

	/** enabledNames are the enabled definition names keyed by ID. */
	function enabledNames() {
		$out = [];

		foreach ($this->enabled() as $def) {
			$out[$def->getId()] = $def->getName();
		}

		return $out;
	}
}
