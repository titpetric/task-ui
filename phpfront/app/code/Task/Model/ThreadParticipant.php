<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// ThreadParticipant is a row of the thread_participant table.
class ThreadParticipant {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["thread_id", "user_id", "user_name", "last_read_at", "created_at"];

	/** primary is the primary key columns. */
	public static $primary = ["thread_id", "user_id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["last_read_at", "created_at"];
	/** Thread ID */
	var $thread_id = "";
	/** User ID */
	var $user_id = "";
	/** User Name */
	var $user_name = "";
	/** Last Read At */
	var $last_read_at = "";
	/** Created At */
	var $created_at = "";

	static function TABLE() {
		return "thread_participant";
	}

	function __construct($row = []) {
		$this->thread_id = \Task\Row::text($row, "thread_id");
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->user_name = \Task\Row::text($row, "user_name");
		$this->last_read_at = \Task\Row::stamp($row, "last_read_at");
		$this->created_at = \Task\Row::stamp($row, "created_at");
	}
	/** getThreadId is Thread ID. */
	function getThreadId() {
		return $this->thread_id;
	}

	/** setThreadId sets Thread ID. */
	function setThreadId($value) {
		$this->thread_id = $value;

		return $this;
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
	/** getUserName is User Name. */
	function getUserName() {
		return $this->user_name;
	}

	/** setUserName sets User Name. */
	function setUserName($value) {
		$this->user_name = $value;

		return $this;
	}
	/** getLastReadAt is Last Read At. */
	function getLastReadAt() {
		return $this->last_read_at;
	}

	/** setLastReadAt sets Last Read At. */
	function setLastReadAt($value) {
		$this->last_read_at = $value;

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
			$out[] = new ThreadParticipant($row);
		}

		return $out;
	}
}
