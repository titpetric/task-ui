<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// UserAgentProfile is a row of the user_agent_profile table.
class UserAgentProfile {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = [
		"user_id",
		"harness",
		"model_id",
		"default_agent",
		"system_prompt",
		"created_at",
		"updated_at",
	];

	/** primary is the primary key columns. */
	public static $primary = ["user_id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["created_at", "updated_at"];
	/** User ID */
	var $user_id = "";
	/** Harness */
	var $harness = "";
	/** Model ID */
	var $model_id = "";
	/** Default Agent */
	var $default_agent = false;
	/** System Prompt */
	var $system_prompt = "";
	/** Created At */
	var $created_at = "";
	/** Updated At */
	var $updated_at = "";

	static function TABLE() {
		return "user_agent_profile";
	}

	function __construct($row = []) {
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->harness = \Task\Row::text($row, "harness");
		$this->model_id = \Task\Row::text($row, "model_id");
		$this->default_agent = \Task\Row::flag($row, "default_agent");
		$this->system_prompt = \Task\Row::text($row, "system_prompt");
		$this->created_at = \Task\Row::stamp($row, "created_at");
		$this->updated_at = \Task\Row::stamp($row, "updated_at");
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
	/** getDefaultAgent is Default Agent. */
	function getDefaultAgent() {
		return $this->default_agent;
	}

	/** setDefaultAgent sets Default Agent. */
	function setDefaultAgent($value) {
		$this->default_agent = $value;

		return $this;
	}
	/** getSystemPrompt is System Prompt. */
	function getSystemPrompt() {
		return $this->system_prompt;
	}

	/** setSystemPrompt sets System Prompt. */
	function setSystemPrompt($value) {
		$this->system_prompt = $value;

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
			$out[] = new UserAgentProfile($row);
		}

		return $out;
	}
}
