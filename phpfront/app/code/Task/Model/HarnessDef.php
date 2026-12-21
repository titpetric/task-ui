<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// HarnessDef is a row of the harness_def table.
class HarnessDef {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = [
		"id",
		"name",
		"command",
		"args",
		"install",
		"description",
		"sort",
		"created_at",
		"updated_at",
		"start_args",
		"resume_args",
		"enabled",
	];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["created_at", "updated_at"];
	/** ID */
	var $id = "";
	/** Name */
	var $name = "";
	/** Command */
	var $command = "";
	/** Args */
	var $args = "";
	/** Install */
	var $install = "";
	/** Description */
	var $description = "";
	/** Sort */
	var $sort = 0;
	/** Created At */
	var $created_at = "";
	/** Updated At */
	var $updated_at = "";
	/** Start Args */
	var $start_args = "";
	/** Resume Args */
	var $resume_args = "";
	/** Enabled */
	var $enabled = 0;

	static function TABLE() {
		return "harness_def";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::text($row, "id");
		$this->name = \Task\Row::text($row, "name");
		$this->command = \Task\Row::text($row, "command");
		$this->args = \Task\Row::text($row, "args");
		$this->install = \Task\Row::text($row, "install");
		$this->description = \Task\Row::text($row, "description");
		$this->sort = \Task\Row::number($row, "sort");
		$this->created_at = \Task\Row::stamp($row, "created_at");
		$this->updated_at = \Task\Row::stamp($row, "updated_at");
		$this->start_args = \Task\Row::text($row, "start_args");
		$this->resume_args = \Task\Row::text($row, "resume_args");
		$this->enabled = \Task\Row::number($row, "enabled");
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
	/** getName is Name. */
	function getName() {
		return $this->name;
	}

	/** setName sets Name. */
	function setName($value) {
		$this->name = $value;

		return $this;
	}
	/** getCommand is Command. */
	function getCommand() {
		return $this->command;
	}

	/** setCommand sets Command. */
	function setCommand($value) {
		$this->command = $value;

		return $this;
	}
	/** getArgs is Args. */
	function getArgs() {
		return $this->args;
	}

	/** setArgs sets Args. */
	function setArgs($value) {
		$this->args = $value;

		return $this;
	}
	/** getInstall is Install. */
	function getInstall() {
		return $this->install;
	}

	/** setInstall sets Install. */
	function setInstall($value) {
		$this->install = $value;

		return $this;
	}
	/** getDescription is Description. */
	function getDescription() {
		return $this->description;
	}

	/** setDescription sets Description. */
	function setDescription($value) {
		$this->description = $value;

		return $this;
	}
	/** getSort is Sort. */
	function getSort() {
		return $this->sort;
	}

	/** setSort sets Sort. */
	function setSort($value) {
		$this->sort = $value;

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
	/** getStartArgs is Start Args. */
	function getStartArgs() {
		return $this->start_args;
	}

	/** setStartArgs sets Start Args. */
	function setStartArgs($value) {
		$this->start_args = $value;

		return $this;
	}
	/** getResumeArgs is Resume Args. */
	function getResumeArgs() {
		return $this->resume_args;
	}

	/** setResumeArgs sets Resume Args. */
	function setResumeArgs($value) {
		$this->resume_args = $value;

		return $this;
	}
	/** getEnabled is Enabled. */
	function getEnabled() {
		return $this->enabled;
	}

	/** setEnabled sets Enabled. */
	function setEnabled($value) {
		$this->enabled = $value;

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
			$out[] = new HarnessDef($row);
		}

		return $out;
	}
}
