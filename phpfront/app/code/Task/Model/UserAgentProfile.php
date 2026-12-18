<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// UserAgentProfile is a row of the user_agent_profile table.
class UserAgentProfile {
	/** TABLE is the table a row of this model comes from. */
	const TABLE = "user_agent_profile";

	/** fields is every column, in the order the schema declares them. */
	public static $fields = [
		"user_id",
		"harness",
		"provider",
		"base_url",
		"model",
		"default_agent",
		"system_prompt",
		"created_at",
		"updated_at",
		"combo_id",
	];

	/** primary is the primary key columns. */
	public static $primary = ["user_id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["created_at", "updated_at"];
	/** User ID */
	var $user_id = "";
	/** Harness */
	var $harness = "";
	/** Provider */
	var $provider = "";
	/** Base URL */
	var $base_url = "";
	/** Model */
	var $model = "";
	/** Default Agent */
	var $default_agent = false;
	/** System Prompt */
	var $system_prompt = "";
	/** Created At */
	var $created_at = "";
	/** Updated At */
	var $updated_at = "";
	/** Combo ID */
	var $combo_id = "";

	function __construct($row = []) {
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->harness = \Task\Row::text($row, "harness");
		$this->provider = \Task\Row::text($row, "provider");
		$this->base_url = \Task\Row::text($row, "base_url");
		$this->model = \Task\Row::text($row, "model");
		$this->default_agent = \Task\Row::flag($row, "default_agent");
		$this->system_prompt = \Task\Row::text($row, "system_prompt");
		$this->created_at = \Task\Row::stamp($row, "created_at");
		$this->updated_at = \Task\Row::stamp($row, "updated_at");
		$this->combo_id = \Task\Row::text($row, "combo_id");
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
	/** getProvider is Provider. */
	function getProvider() {
		return $this->provider;
	}

	/** setProvider sets Provider. */
	function setProvider($value) {
		$this->provider = $value;

		return $this;
	}
	/** getBaseUrl is Base URL. */
	function getBaseUrl() {
		return $this->base_url;
	}

	/** setBaseUrl sets Base URL. */
	function setBaseUrl($value) {
		$this->base_url = $value;

		return $this;
	}
	/** getModel is Model. */
	function getModel() {
		return $this->model;
	}

	/** setModel sets Model. */
	function setModel($value) {
		$this->model = $value;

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
	/** getComboId is Combo ID. */
	function getComboId() {
		return $this->combo_id;
	}

	/** setComboId sets Combo ID. */
	function setComboId($value) {
		$this->combo_id = $value;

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
