<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// ModelResource is a row of the model_resource table.
class ModelResource {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = [
		"id",
		"name",
		"provider",
		"base_url",
		"model",
		"default_resource",
		"created_at",
		"updated_at",
	];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["created_at", "updated_at"];
	/** ID */
	var $id = "";
	/** Name */
	var $name = "";
	/** Provider */
	var $provider = "";
	/** Base URL */
	var $base_url = "";
	/** Model */
	var $model = "";
	/** Default Resource */
	var $default_resource = false;
	/** Created At */
	var $created_at = "";
	/** Updated At */
	var $updated_at = "";

	static function TABLE() {
		return "model_resource";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::text($row, "id");
		$this->name = \Task\Row::text($row, "name");
		$this->provider = \Task\Row::text($row, "provider");
		$this->base_url = \Task\Row::text($row, "base_url");
		$this->model = \Task\Row::text($row, "model");
		$this->default_resource = \Task\Row::flag($row, "default_resource");
		$this->created_at = \Task\Row::stamp($row, "created_at");
		$this->updated_at = \Task\Row::stamp($row, "updated_at");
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
	/** getName is Name. */
	function getName() {
		return $this->name;
	}

	/** setName sets Name. */
	function setName($value) {
		$this->name = $value;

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
	/** getDefaultResource is Default Resource. */
	function getDefaultResource() {
		return $this->default_resource;
	}

	/** setDefaultResource sets Default Resource. */
	function setDefaultResource($value) {
		$this->default_resource = $value;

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
			$out[] = new ModelResource($row);
		}

		return $out;
	}
}
