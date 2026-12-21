<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// Comment is a row of the comment table.
class Comment {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = [
		"id",
		"thread_id",
		"user_id",
		"user_name",
		"body",
		"mentions",
		"spoken",
		"audio_path",
		"state",
		"run_id",
		"agent",
		"edited_at",
		"created_at",
	];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["edited_at", "created_at"];
	/** ID */
	var $id = "";
	/** Thread ID */
	var $thread_id = "";
	/** User ID */
	var $user_id = "";
	/** User Name */
	var $user_name = "";
	/** Body */
	var $body = "";
	/** Mentions */
	var $mentions = "";
	/** Spoken */
	var $spoken = "";
	/** Audio Path */
	var $audio_path = "";
	/** State */
	var $state = "";
	/** Run ID */
	var $run_id = "";
	/** Agent */
	var $agent = "";
	/** Edited At */
	var $edited_at = "";
	/** Created At */
	var $created_at = "";

	static function TABLE() {
		return "comment";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::text($row, "id");
		$this->thread_id = \Task\Row::text($row, "thread_id");
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->user_name = \Task\Row::text($row, "user_name");
		$this->body = \Task\Row::text($row, "body");
		$this->mentions = \Task\Row::text($row, "mentions");
		$this->spoken = \Task\Row::text($row, "spoken");
		$this->audio_path = \Task\Row::text($row, "audio_path");
		$this->state = \Task\Row::text($row, "state");
		$this->run_id = \Task\Row::text($row, "run_id");
		$this->agent = \Task\Row::text($row, "agent");
		$this->edited_at = \Task\Row::stamp($row, "edited_at");
		$this->created_at = \Task\Row::stamp($row, "created_at");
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
	/** getThreadId is Thread ID. */
	function getThreadId() {
		return $this->thread_id;
	}

	/** setThreadId sets Thread ID. */
	function setThreadId($value) {
		$this->thread_id = $value;

		return $this;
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
	/** getUserName is User Name. */
	function getUserName() {
		return $this->user_name;
	}

	/** setUserName sets User Name. */
	function setUserName($value) {
		$this->user_name = $value;

		return $this;
	}
	/** getBody is Body. */
	function getBody() {
		return $this->body;
	}

	/** setBody sets Body. */
	function setBody($value) {
		$this->body = $value;

		return $this;
	}
	/** getMentions is Mentions. */
	function getMentions() {
		return $this->mentions;
	}

	/** setMentions sets Mentions. */
	function setMentions($value) {
		$this->mentions = $value;

		return $this;
	}
	/** getSpoken is Spoken. */
	function getSpoken() {
		return $this->spoken;
	}

	/** setSpoken sets Spoken. */
	function setSpoken($value) {
		$this->spoken = $value;

		return $this;
	}
	/** getAudioPath is Audio Path. */
	function getAudioPath() {
		return $this->audio_path;
	}

	/** setAudioPath sets Audio Path. */
	function setAudioPath($value) {
		$this->audio_path = $value;

		return $this;
	}
	/** getState is State. */
	function getState() {
		return $this->state;
	}

	/** setState sets State. */
	function setState($value) {
		$this->state = $value;

		return $this;
	}
	/** getRunId is Run ID. */
	function getRunId() {
		return $this->run_id;
	}

	/** setRunId sets Run ID. */
	function setRunId($value) {
		$this->run_id = $value;

		return $this;
	}
	/** getAgent is Agent. */
	function getAgent() {
		return $this->agent;
	}

	/** setAgent sets Agent. */
	function setAgent($value) {
		$this->agent = $value;

		return $this;
	}
	/** getEditedAt is Edited At. */
	function getEditedAt() {
		return $this->edited_at;
	}

	/** setEditedAt sets Edited At. */
	function setEditedAt($value) {
		$this->edited_at = $value;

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
			$out[] = new Comment($row);
		}

		return $out;
	}
}
