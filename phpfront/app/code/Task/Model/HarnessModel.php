<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// HarnessModel is a row of the harness_model table.
class HarnessModel {
	/** TABLE is the table a row of this model comes from. */
	const TABLE = "harness_model";

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["id", "name", "harness", "model_id", "default_combo", "created_at", "updated_at"];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["created_at", "updated_at"];
	/** ID */
	var $id = "";
	/** Name */
	var $name = "";
	/** Harness */
	var $harness = "";
	/** Model ID */
	var $model_id = "";
	/** Default Combo */
	var $default_combo = false;
	/** Created At */
	var $created_at = "";
	/** Updated At */
	var $updated_at = "";

	function __construct($row = []) {
		$this->id = \Task\Row::text($row, "id");
		$this->name = \Task\Row::text($row, "name");
		$this->harness = \Task\Row::text($row, "harness");
		$this->model_id = \Task\Row::text($row, "model_id");
		$this->default_combo = \Task\Row::flag($row, "default_combo");
		$this->created_at = \Task\Row::stamp($row, "created_at");
		$this->updated_at = \Task\Row::stamp($row, "updated_at");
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
	/** getHarness is Harness. */
	function getHarness() {
		return $this->harness;
	}

	/** setHarness sets Harness. */
	function setHarness($value) {
		$this->harness = $value;

		return $this;
	}
	/** getModelId is Model ID. */
	function getModelId() {
		return $this->model_id;
	}

	/** setModelId sets Model ID. */
	function setModelId($value) {
		$this->model_id = $value;

		return $this;
	}
	/** getDefaultCombo is Default Combo. */
	function getDefaultCombo() {
		return $this->default_combo;
	}

	/** setDefaultCombo sets Default Combo. */
	function setDefaultCombo($value) {
		$this->default_combo = $value;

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
			$out[] = new HarnessModel($row);
		}

		return $out;
	}
}
