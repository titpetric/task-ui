<?php

namespace Task;

// Policy is a subject's entries: an effect per path, as the
// permission_policy rows hold them. No entry inherits.
class Policy {
	/** ALLOW and DENY are the two effects an entry may carry. */

	/** ROLE and USER are the two kinds of subject. */

	/** ALL is the rule that stands for every rule of a section. */
	var $entries = [];

	static function ALLOW() {
		return "allow";
	}

	static function DENY() {
		return "deny";
	}

	static function ROLE() {
		return "role";
	}

	static function USER() {
		return "user";
	}

	static function ALL() {
		return "all";
	}

	function __construct($entries = []) {
		$this->entries = is_array($entries) ? $entries : [];
	}

	/**
	 * effect is what this policy says about a path, "" where it says
	 * nothing. A section's all stands for every rule of the section, and
	 * where all and the rule disagree the deny decides.
	 */
	function effect($path) {
		$effect = isset($this->entries[$path]) ? $this->entries[$path] : "";

		if (Permission::extra($path)) {
			return $effect;
		}

		$parts = explode("/", $path, 2);

		if (count($parts) !== 2) {
			return $effect;
		}

		$all = isset($this->entries[$parts[0] . "/" . self::ALL()]) ? $this->entries[$parts[0] . "/" . self::ALL()] : "";

		if ($all === self::DENY() || $effect === "") {
			$effect = $all;
		}

		return $effect;
	}

	/**
	 * set writes an entry, or removes it when the effect is "". The removal
	 * goes through a local, because the flatstack engine compiles no unset of
	 * an index of a property access.
	 */
	function set($path, $effect) {
		if ($effect === "") {
			$entries = $this->entries;
			unset($entries[$path]);
			$this->entries = $entries;

			return $this;
		}

		$this->entries[$path] = $effect;

		return $this;
	}
}
