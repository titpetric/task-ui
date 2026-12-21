<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// AskChunkVec is a row of the ask_chunk_vec table.
class AskChunkVec {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["chunk_id", "vec"];

	/** primary is the primary key columns. */
	public static $primary = ["chunk_id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = [];
	/** Chunk ID */
	var $chunk_id = 0;
	/** Vec */
	var $vec = "";

	static function TABLE() {
		return "ask_chunk_vec";
	}

	function __construct($row = []) {
		$this->chunk_id = \Task\Row::number($row, "chunk_id");
		$this->vec = \Task\Row::text($row, "vec");
	}
	/** getChunkId is Chunk ID. */
	function getChunkId() {
		return $this->chunk_id;
	}

	/** setChunkId sets Chunk ID. */
	function setChunkId($value) {
		$this->chunk_id = $value;

		return $this;
	}
	/** getVec is Vec. */
	function getVec() {
		return $this->vec;
	}

	/** setVec sets Vec. */
	function setVec($value) {
		$this->vec = $value;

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
			$out[] = new AskChunkVec($row);
		}

		return $out;
	}
}
