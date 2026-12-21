<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// AskSymbol is a row of the ask_symbol table.
class AskSymbol {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["id", "doc_id", "name", "kind", "line", "signature", "parent"];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = [];
	/** ID */
	var $id = 0;
	/** Doc ID */
	var $doc_id = 0;
	/** Name */
	var $name = "";
	/** Kind */
	var $kind = "";
	/** Line */
	var $line = 0;
	/** Signature */
	var $signature = "";
	/** Parent */
	var $parent = "";

	static function TABLE() {
		return "ask_symbol";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::number($row, "id");
		$this->doc_id = \Task\Row::number($row, "doc_id");
		$this->name = \Task\Row::text($row, "name");
		$this->kind = \Task\Row::text($row, "kind");
		$this->line = \Task\Row::number($row, "line");
		$this->signature = \Task\Row::text($row, "signature");
		$this->parent = \Task\Row::text($row, "parent");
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
	/** getDocId is Doc ID. */
	function getDocId() {
		return $this->doc_id;
	}

	/** setDocId sets Doc ID. */
	function setDocId($value) {
		$this->doc_id = $value;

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
	/** getKind is Kind. */
	function getKind() {
		return $this->kind;
	}

	/** setKind sets Kind. */
	function setKind($value) {
		$this->kind = $value;

		return $this;
	}
	/** getLine is Line. */
	function getLine() {
		return $this->line;
	}

	/** setLine sets Line. */
	function setLine($value) {
		$this->line = $value;

		return $this;
	}
	/** getSignature is Signature. */
	function getSignature() {
		return $this->signature;
	}

	/** setSignature sets Signature. */
	function setSignature($value) {
		$this->signature = $value;

		return $this;
	}
	/** getParent is Parent. */
	function getParent() {
		return $this->parent;
	}

	/** setParent sets Parent. */
	function setParent($value) {
		$this->parent = $value;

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
			$out[] = new AskSymbol($row);
		}

		return $out;
	}
}
