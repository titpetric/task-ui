<?php

namespace Task;

// Agent is the agent users' harnesses and endpoints, and the one marked the
// default: the agent a prompt starts as when it names none.
class Agent {
	/** harnesses are the enabled harnesses by ID, in display order. */
	static function harnesses($db = null) {
		$store = new Settings\Harnesses($db);

		return $store->enabledNames();
	}

	/** defaultName is the default agent's name, "" when none is marked. */
	static function defaultName($db = null) {
		$agents = new User\Agents($db);

		return $agents->defaultName();
	}

	/** choices turns a map of value to label into select options, the chosen one marked. */
	static function choices($map, $chosen = "") {
		$out = [];

		foreach ($map as $value => $label) {
			$out[] = [
				"value" => $value,
				"label" => $label,
				"selected" => $value === $chosen,
			];
		}

		return $out;
	}
}
