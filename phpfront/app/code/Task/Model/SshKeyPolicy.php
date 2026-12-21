<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// SshKeyPolicy is a row of the ssh_key_policy table.
class SshKeyPolicy {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["id", "key_name", "role", "created_at"];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["created_at"];
	/** ID */
	var $id = "";
	/** Key Name */
	var $key_name = "";
	/** Role */
	var $role = "";
	/** Created At */
	var $created_at = "";

	static function TABLE() {
		return "ssh_key_policy";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::text($row, "id");
		$this->key_name = \Task\Row::text($row, "key_name");
		$this->role = \Task\Row::text($row, "role");
		$this->created_at = \Task\Row::stamp($row, "created_at");
	}
	/** getId is ID. */
	function getId() {
		return $this->id;
	}

	/** setId sets ID. */
	function setId($value) {
		$this->id = $value;

		return $this;
	}
	/** getKeyName is Key Name. */
	function getKeyName() {
		return $this->key_name;
	}

	/** setKeyName sets Key Name. */
	function setKeyName($value) {
		$this->key_name = $value;

		return $this;
	}
	/** getRole is Role. */
	function getRole() {
		return $this->role;
	}

	/** setRole sets Role. */
	function setRole($value) {
		$this->role = $value;

		return $this;
	}
	/** getCreatedAt is Created At. */
	function getCreatedAt() {
		return $this->created_at;
	}

	/** setCreatedAt sets Created At. */
	function setCreatedAt($value) {
		$this->created_at = $value;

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
			$out[] = new SshKeyPolicy($row);
		}

		return $out;
	}
}
