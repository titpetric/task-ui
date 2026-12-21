<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// AskChunk is a row of the ask_chunk table.
class AskChunk {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["id", "doc_id", "ordinal", "text", "start", "end"];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = [];
	/** ID */
	var $id = 0;
	/** Doc ID */
	var $doc_id = 0;
	/** Ordinal */
	var $ordinal = 0;
	/** Text */
	var $text = "";
	/** Start */
	var $start = 0;
	/** End */
	var $end = 0;

	static function TABLE() {
		return "ask_chunk";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::number($row, "id");
		$this->doc_id = \Task\Row::number($row, "doc_id");
		$this->ordinal = \Task\Row::number($row, "ordinal");
		$this->text = \Task\Row::text($row, "text");
		$this->start = \Task\Row::number($row, "start");
		$this->end = \Task\Row::number($row, "end");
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
	/** getOrdinal is Ordinal. */
	function getOrdinal() {
		return $this->ordinal;
	}

	/** setOrdinal sets Ordinal. */
	function setOrdinal($value) {
		$this->ordinal = $value;

		return $this;
	}
	/** getText is Text. */
	function getText() {
		return $this->text;
	}

	/** setText sets Text. */
	function setText($value) {
		$this->text = $value;

		return $this;
	}
	/** getStart is Start. */
	function getStart() {
		return $this->start;
	}

	/** setStart sets Start. */
	function setStart($value) {
		$this->start = $value;

		return $this;
	}
	/** getEnd is End. */
	function getEnd() {
		return $this->end;
	}

	/** setEnd sets End. */
	function setEnd($value) {
		$this->end = $value;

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
			$out[] = new AskChunk($row);
		}

		return $out;
	}
}
