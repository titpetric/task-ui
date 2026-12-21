<?php

namespace Task;

// AgentColor is the colour an agent is drawn in: one of a fixed palette,
// chosen by the name so it holds across pages and reloads.
class AgentColor {
	/** PALETTE is every colour the dashboard draws an agent in. */
	static function PALETTE() {
		return [
			"#7aa2f7",
			"#9ece6a",
			"#e0af68",
			"#f7768e",
			"#bb9af7",
			"#7dcfff",
			"#ff9e64",
			"#73daca",
			"#c0caf5",
			"#ffc777",
		];
	}

	/** of is the colour of a name, the first one for an empty name. */
	static function of($name) {
		$name = strtolower(trim((string)$name));

		if ($name === "") {
			return self::PALETTE()[0];
		}

		$index = (int)(crc32($name) % count(self::PALETTE()));

		return self::PALETTE()[$index];
	}
}
