<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// UserSetting is a row of the user_setting table.
class UserSetting {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["user_id", "name", "value", "updated_at"];

	/** primary is the primary key columns. */
	public static $primary = ["user_id", "name"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["updated_at"];
	/** User ID */
	var $user_id = "";
	/** Name */
	var $name = "";
	/** Value */
	var $value = "";
	/** Updated At */
	var $updated_at = "";

	static function TABLE() {
		return "user_setting";
	}

	function __construct($row = []) {
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->name = \Task\Row::text($row, "name");
		$this->value = \Task\Row::text($row, "value");
		$this->updated_at = \Task\Row::stamp($row, "updated_at");
	}
	/** getUserId is User ID. */
	function getUserId() {
		return $this->user_id;
	}

	/** setUserId sets User ID. */
	function setUserId($value) {
		$this->user_id = $value;

		return $this;
	}
	/** getName is Name. */
	function getName() {
		return $this->name;
	}

	/** setName sets Name. */
	function setName($value) {
		$this->name = $value;

		return $this;
	}
	/** getValue is Value. */
	function getValue() {
		return $this->value;
	}

	/** setValue sets Value. */
	function setValue($value) {
		$this->value = $value;

		return $this;
	}
	/** getUpdatedAt is Updated At. */
	function getUpdatedAt() {
		return $this->updated_at;
	}

	/** setUpdatedAt sets Updated At. */
	function setUpdatedAt($value) {
		$this->updated_at = $value;

		return $this;
	}

	/** values is this row as the database takes it, keyed by column. */
	function values() {
		return \Task\Row::values($this, self::$stamps);
	}

	/** rows turns what the database answered into models. */
	static function rows($found) {
		$out = [];

		if (!is_array($found)) {
			return $out;
		}

		foreach ($found as $row) {
			$out[] = new UserSetting($row);
		}

		return $out;
	}
}
