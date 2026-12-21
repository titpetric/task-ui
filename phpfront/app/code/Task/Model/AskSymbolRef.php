<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// AskSymbolRef is a row of the ask_symbol_ref table.
class AskSymbolRef {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["from_id", "to_id", "kind"];

	/** primary is the primary key columns. */
	public static $primary = ["from_id", "to_id", "kind"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = [];
	/** From ID */
	var $from_id = 0;
	/** To ID */
	var $to_id = 0;
	/** Kind */
	var $kind = "";

	static function TABLE() {
		return "ask_symbol_ref";
	}

	function __construct($row = []) {
		$this->from_id = \Task\Row::number($row, "from_id");
		$this->to_id = \Task\Row::number($row, "to_id");
		$this->kind = \Task\Row::text($row, "kind");
	}
	/** getFromId is From ID. */
	function getFromId() {
		return $this->from_id;
	}

	/** setFromId sets From ID. */
	function setFromId($value) {
		$this->from_id = $value;

		return $this;
	}
	/** getToId is To ID. */
	function getToId() {
		return $this->to_id;
	}

	/** setToId sets To ID. */
	function setToId($value) {
		$this->to_id = $value;

		return $this;
	}
	/** getKind is Kind. */
	function getKind() {
		return $this->kind;
	}

	/** setKind sets Kind. */
	function setKind($value) {
		$this->kind = $value;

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
			$out[] = new AskSymbolRef($row);
		}

		return $out;
	}
}
