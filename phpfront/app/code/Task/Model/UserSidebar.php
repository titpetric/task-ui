<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// UserSidebar is a row of the user_sidebar table.
class UserSidebar {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["user_id", "href", "position", "hidden", "created_at", "updated_at"];

	/** primary is the primary key columns. */
	public static $primary = ["user_id", "href"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["created_at", "updated_at"];
	/** User ID */
	var $user_id = "";
	/** Href */
	var $href = "";
	/** Position */
	var $position = 0;
	/** Hidden */
	var $hidden = false;
	/** Created At */
	var $created_at = "";
	/** Updated At */
	var $updated_at = "";

	static function TABLE() {
		return "user_sidebar";
	}

	function __construct($row = []) {
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->href = \Task\Row::text($row, "href");
		$this->position = \Task\Row::number($row, "position");
		$this->hidden = \Task\Row::flag($row, "hidden");
		$this->created_at = \Task\Row::stamp($row, "created_at");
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
	/** getHref is Href. */
	function getHref() {
		return $this->href;
	}

	/** setHref sets Href. */
	function setHref($value) {
		$this->href = $value;

		return $this;
	}
	/** getPosition is Position. */
	function getPosition() {
		return $this->position;
	}

	/** setPosition sets Position. */
	function setPosition($value) {
		$this->position = $value;

		return $this;
	}
	/** getHidden is Hidden. */
	function getHidden() {
		return $this->hidden;
	}

	/** setHidden sets Hidden. */
	function setHidden($value) {
		$this->hidden = $value;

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
			$out[] = new UserSidebar($row);
		}

		return $out;
	}
}
