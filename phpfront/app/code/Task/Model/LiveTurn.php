<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// LiveTurn is a row of the live_turn table.
class LiveTurn {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = [
		"id",
		"thread_id",
		"question_id",
		"answer_id",
		"user_id",
		"user_name",
		"state",
		"claude_uuid",
		"error",
		"created_at",
		"sent_at",
		"answered_at",
	];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["created_at", "sent_at", "answered_at"];
	/** ID */
	var $id = "";
	/** Thread ID */
	var $thread_id = "";
	/** Question ID */
	var $question_id = "";
	/** Answer ID */
	var $answer_id = "";
	/** User ID */
	var $user_id = "";
	/** User Name */
	var $user_name = "";
	/** State */
	var $state = "";
	/** Claude UUID */
	var $claude_uuid = "";
	/** Error */
	var $error = "";
	/** Created At */
	var $created_at = "";
	/** Sent At */
	var $sent_at = "";
	/** Answered At */
	var $answered_at = "";

	static function TABLE() {
		return "live_turn";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::text($row, "id");
		$this->thread_id = \Task\Row::text($row, "thread_id");
		$this->question_id = \Task\Row::text($row, "question_id");
		$this->answer_id = \Task\Row::text($row, "answer_id");
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->user_name = \Task\Row::text($row, "user_name");
		$this->state = \Task\Row::text($row, "state");
		$this->claude_uuid = \Task\Row::text($row, "claude_uuid");
		$this->error = \Task\Row::text($row, "error");
		$this->created_at = \Task\Row::stamp($row, "created_at");
		$this->sent_at = \Task\Row::stamp($row, "sent_at");
		$this->answered_at = \Task\Row::stamp($row, "answered_at");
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
	/** getQuestionId is Question ID. */
	function getQuestionId() {
		return $this->question_id;
	}

	/** setQuestionId sets Question ID. */
	function setQuestionId($value) {
		$this->question_id = $value;

		return $this;
	}
	/** getAnswerId is Answer ID. */
	function getAnswerId() {
		return $this->answer_id;
	}

	/** setAnswerId sets Answer ID. */
	function setAnswerId($value) {
		$this->answer_id = $value;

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
	/** getState is State. */
	function getState() {
		return $this->state;
	}

	/** setState sets State. */
	function setState($value) {
		$this->state = $value;

		return $this;
	}
	/** getClaudeUuid is Claude UUID. */
	function getClaudeUuid() {
		return $this->claude_uuid;
	}

	/** setClaudeUuid sets Claude UUID. */
	function setClaudeUuid($value) {
		$this->claude_uuid = $value;

		return $this;
	}
	/** getError is Error. */
	function getError() {
		return $this->error;
	}

	/** setError sets Error. */
	function setError($value) {
		$this->error = $value;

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
	/** getSentAt is Sent At. */
	function getSentAt() {
		return $this->sent_at;
	}

	/** setSentAt sets Sent At. */
	function setSentAt($value) {
		$this->sent_at = $value;

		return $this;
	}
	/** getAnsweredAt is Answered At. */
	function getAnsweredAt() {
		return $this->answered_at;
	}

	/** setAnsweredAt sets Answered At. */
	function setAnsweredAt($value) {
		$this->answered_at = $value;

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
			$out[] = new LiveTurn($row);
		}

		return $out;
	}
}
