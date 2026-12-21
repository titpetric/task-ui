<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// AskSymbolEdge is a row of the ask_symbol_edge table.
class AskSymbolEdge {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["from_name", "to_name", "kind", "doc_id"];

	/** primary is the primary key columns. */
	public static $primary = ["from_name", "to_name", "kind", "doc_id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = [];
	/** From Name */
	var $from_name = "";
	/** To Name */
	var $to_name = "";
	/** Kind */
	var $kind = "";
	/** Doc ID */
	var $doc_id = 0;

	static function TABLE() {
		return "ask_symbol_edge";
	}

	function __construct($row = []) {
		$this->from_name = \Task\Row::text($row, "from_name");
		$this->to_name = \Task\Row::text($row, "to_name");
		$this->kind = \Task\Row::text($row, "kind");
		$this->doc_id = \Task\Row::number($row, "doc_id");
	}
	/** getFromName is From Name. */
	function getFromName() {
		return $this->from_name;
	}

	/** setFromName sets From Name. */
	function setFromName($value) {
		$this->from_name = $value;

		return $this;
	}
	/** getToName is To Name. */
	function getToName() {
		return $this->to_name;
	}

	/** setToName sets To Name. */
	function setToName($value) {
		$this->to_name = $value;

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
	/** getDocId is Doc ID. */
	function getDocId() {
		return $this->doc_id;
	}

	/** setDocId sets Doc ID. */
	function setDocId($value) {
		$this->doc_id = $value;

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
			$out[] = new AskSymbolEdge($row);
		}

		return $out;
	}
}
