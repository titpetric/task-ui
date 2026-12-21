<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// AskRoot is a row of the ask_root table.
class AskRoot {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["id", "workspace", "project", "path"];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = [];
	/** ID */
	var $id = 0;
	/** Workspace */
	var $workspace = "";
	/** Project */
	var $project = "";
	/** Path */
	var $path = "";

	static function TABLE() {
		return "ask_root";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::number($row, "id");
		$this->workspace = \Task\Row::text($row, "workspace");
		$this->project = \Task\Row::text($row, "project");
		$this->path = \Task\Row::text($row, "path");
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
	/** getWorkspace is Workspace. */
	function getWorkspace() {
		return $this->workspace;
	}

	/** setWorkspace sets Workspace. */
	function setWorkspace($value) {
		$this->workspace = $value;

		return $this;
	}
	/** getProject is Project. */
	function getProject() {
		return $this->project;
	}

	/** setProject sets Project. */
	function setProject($value) {
		$this->project = $value;

		return $this;
	}
	/** getPath is Path. */
	function getPath() {
		return $this->path;
	}

	/** setPath sets Path. */
	function setPath($value) {
		$this->path = $value;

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
			$out[] = new AskRoot($row);
		}

		return $out;
	}
}
