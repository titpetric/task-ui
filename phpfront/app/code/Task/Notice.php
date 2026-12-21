<?php

namespace Task;

// Notice is the predefined list of messages a page may show from ?notice= and ?error=.
class Notice {
	/** MESSAGES are the query values a successful change may report. */
	static function MESSAGES() {
		return [
			"Schedule added" => "Schedule added",
			"Schedule saved" => "Schedule saved",
			"Roles saved" => "Roles saved",
			"Agent saved" => "Agent saved",
			"Settings saved" => "Settings saved",
			"Sidebar saved" => "Sidebar saved",
			"Permissions saved" => "Permissions saved",
			"Harness installed" => "Harness installed",
			"User added" => "User added",
			"User saved" => "User saved",
			"User deleted" => "User deleted",
			"Harness added" => "Harness added",
			"Harness saved" => "Harness saved",
			"Harness deleted" => "Harness deleted",
			"Telemetry saved" => "Telemetry saved",
			"Data retention saved" => "Data retention saved",
			"Integration saved" => "Integration saved",
			"Model resource added" => "Model resource added",
			"Model resource saved" => "Model resource saved",
			"Model resource deleted" => "Model resource deleted",
			"Project added" => "Project added",
			"Project saved" => "Project saved",
			"Key generated" => "Key generated",
			"Key uploaded" => "Key uploaded",
			"Key rotated" => "Key rotated",
			"Links saved" => "Links saved",
			"Workspace added" => "Workspace added",
			"Workspace saved" => "Workspace saved",
			"Workspace deleted" => "Workspace deleted",
			"Workspace imported" => "Workspace imported",
			"Workspace moved" => "Workspace moved",
			"Home repository cloned" => "Home repository cloned",
			"Home repository removed" => "Home repository removed",
			"Variable added" => "Variable added",
			"Variable saved" => "Variable saved",
			"Backlog length saved" => "Backlog length saved",
			"Parent environment saved" => "Parent environment saved",
			"Tooling checked" => "Tooling checked",
			"Tool checked" => "Tool checked",
			"Host added" => "Host added",
			"The host is out of the inventory." => "The host is out of the inventory.",
			"Ask index built" => "Ask index built",
			"Ask index up to date" => "Ask index up to date",
		];
	}

	/** ERRORS are the query values a failed change may report. */
	static function ERRORS() {
		return [
			"A host goes in by the address ssh signs in to: a name or an IP." => "A host goes in by the address ssh signs in to: a name or an IP.",
			"The inventory holds that address already." => "The inventory holds that address already.",
			"No ssh login of the instance signs in to that address. task-ui tried debian and root with every key under Settings, Keys; check that the host accepts one of those users." => "No ssh login of the instance signs in to that address. task-ui tried debian and root with every key under Settings, Keys; check that the host accepts one of those users.",
			"The index did not build." => "The index did not build.",
		];
	}

	/** notice returns the message of a notice query value, empty when it is not predefined. */
	static function notice($key) {
		return isset(self::MESSAGES()[$key]) ? self::MESSAGES()[$key] : "";
	}

	/** error returns the message of an error query value, empty when it is not predefined. */
	static function error($key) {
		return isset(self::ERRORS()[$key]) ? self::ERRORS()[$key] : "";
	}
}
