<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// LiveSession is a row of the live_session table.
class LiveSession {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = [
		"thread_id",
		"user_id",
		"user_name",
		"claude_session",
		"dir",
		"workspace_id",
		"state",
		"error",
		"started_at",
		"last_turn_at",
		"idle_at",
		"created_at",
		"updated_at",
	];

	/** primary is the primary key columns. */
	public static $primary = ["thread_id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["started_at", "last_turn_at", "idle_at", "created_at", "updated_at"];
	/** Thread ID */
	var $thread_id = "";
	/** User ID */
	var $user_id = "";
	/** User Name */
	var $user_name = "";
	/** Claude Session */
	var $claude_session = "";
	/** Dir */
	var $dir = "";
	/** Workspace ID */
	var $workspace_id = "";
	/** State */
	var $state = "";
	/** Error */
	var $error = "";
	/** Started At */
	var $started_at = "";
	/** Last Turn At */
	var $last_turn_at = "";
	/** Idle At */
	var $idle_at = "";
	/** Created At */
	var $created_at = "";
	/** Updated At */
	var $updated_at = "";

	static function TABLE() {
		return "live_session";
	}

	function __construct($row = []) {
		$this->thread_id = \Task\Row::text($row, "thread_id");
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->user_name = \Task\Row::text($row, "user_name");
		$this->claude_session = \Task\Row::text($row, "claude_session");
		$this->dir = \Task\Row::text($row, "dir");
		$this->workspace_id = \Task\Row::text($row, "workspace_id");
		$this->state = \Task\Row::text($row, "state");
		$this->error = \Task\Row::text($row, "error");
		$this->started_at = \Task\Row::stamp($row, "started_at");
		$this->last_turn_at = \Task\Row::stamp($row, "last_turn_at");
		$this->idle_at = \Task\Row::stamp($row, "idle_at");
		$this->created_at = \Task\Row::stamp($row, "created_at");
		$this->updated_at = \Task\Row::stamp($row, "updated_at");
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
	/** getClaudeSession is Claude Session. */
	function getClaudeSession() {
		return $this->claude_session;
	}

	/** setClaudeSession sets Claude Session. */
	function setClaudeSession($value) {
		$this->claude_session = $value;

		return $this;
	}
	/** getDir is Dir. */
	function getDir() {
		return $this->dir;
	}

	/** setDir sets Dir. */
	function setDir($value) {
		$this->dir = $value;

		return $this;
	}
	/** getWorkspaceId is Workspace ID. */
	function getWorkspaceId() {
		return $this->workspace_id;
	}

	/** setWorkspaceId sets Workspace ID. */
	function setWorkspaceId($value) {
		$this->workspace_id = $value;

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
	/** getError is Error. */
	function getError() {
		return $this->error;
	}

	/** setError sets Error. */
	function setError($value) {
		$this->error = $value;

		return $this;
	}
	/** getStartedAt is Started At. */
	function getStartedAt() {
		return $this->started_at;
	}

	/** setStartedAt sets Started At. */
	function setStartedAt($value) {
		$this->started_at = $value;

		return $this;
	}
	/** getLastTurnAt is Last Turn At. */
	function getLastTurnAt() {
		return $this->last_turn_at;
	}

	/** setLastTurnAt sets Last Turn At. */
	function setLastTurnAt($value) {
		$this->last_turn_at = $value;

		return $this;
	}
	/** getIdleAt is Idle At. */
	function getIdleAt() {
		return $this->idle_at;
	}

	/** setIdleAt sets Idle At. */
	function setIdleAt($value) {
		$this->idle_at = $value;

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
			$out[] = new LiveSession($row);
		}

		return $out;
	}
}
