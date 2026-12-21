<?php

namespace Task;

// RolePicker is the select a user's role is chosen from.
class RolePicker {
	/** LABEL is the field label. */
	static function LABEL() {
		return "Role";
	}

	/** HELP is the line under the select. */
	static function HELP() {
		return "Admin can do everything. Runner can run jobs and edit their own work. Viewer can read only.";
	}

	/** field is the role picker scope, the chosen role marked. */
	static function field($value, $over = []) {
		$options = [];

		foreach (User::ROLES() as $role) {
			$options[] = [
				"value" => $role,
				"label" => ucfirst($role),
				"selected" => $role === $value,
			];
		}

		return array_merge([
			"id" => "u-role",
			"name" => "role",
			"label" => self::LABEL(),
			"help" => self::HELP(),
			"options" => $options,
			"disabled" => false,
		], $over);
	}
}
