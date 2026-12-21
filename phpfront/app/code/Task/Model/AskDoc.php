<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// AskDoc is a row of the ask_doc table.
class AskDoc {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = ["id", "path", "hash", "chunker", "ingested_at", "root_id"];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = [];
	/** ID */
	var $id = 0;
	/** Path */
	var $path = "";
	/** Hash */
	var $hash = "";
	/** Chunker */
	var $chunker = 0;
	/** Ingested At */
	var $ingested_at = "";
	/** Root ID */
	var $root_id = 0;

	static function TABLE() {
		return "ask_doc";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::number($row, "id");
		$this->path = \Task\Row::text($row, "path");
		$this->hash = \Task\Row::text($row, "hash");
		$this->chunker = \Task\Row::number($row, "chunker");
		$this->ingested_at = \Task\Row::text($row, "ingested_at");
		$this->root_id = \Task\Row::number($row, "root_id");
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
	/** getPath is Path. */
	function getPath() {
		return $this->path;
	}

	/** setPath sets Path. */
	function setPath($value) {
		$this->path = $value;

		return $this;
	}
	/** getHash is Hash. */
	function getHash() {
		return $this->hash;
	}

	/** setHash sets Hash. */
	function setHash($value) {
		$this->hash = $value;

		return $this;
	}
	/** getChunker is Chunker. */
	function getChunker() {
		return $this->chunker;
	}

	/** setChunker sets Chunker. */
	function setChunker($value) {
		$this->chunker = $value;

		return $this;
	}
	/** getIngestedAt is Ingested At. */
	function getIngestedAt() {
		return $this->ingested_at;
	}

	/** setIngestedAt sets Ingested At. */
	function setIngestedAt($value) {
		$this->ingested_at = $value;

		return $this;
	}
	/** getRootId is Root ID. */
	function getRootId() {
		return $this->root_id;
	}

	/** setRootId sets Root ID. */
	function setRootId($value) {
		$this->root_id = $value;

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
			$out[] = new AskDoc($row);
		}

		return $out;
	}
}
