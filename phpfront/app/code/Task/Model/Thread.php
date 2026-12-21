<?php

// Code generated from schema/schema.yml by tools/models.php. DO NOT EDIT.

namespace Task\Model;

// Thread is a row of the thread table.
class Thread {
	/** TABLE is the table a row of this model comes from. */

	/** fields is every column, in the order the schema declares them. */
	public static $fields = [
		"id",
		"workspace_id",
		"project_id",
		"folder",
		"kind",
		"title",
		"user_id",
		"user_name",
		"agent",
		"state",
		"run_id",
		"about_run_id",
		"about_workflow_run_id",
		"origin",
		"area",
		"fork_of",
		"report_markdown",
		"deleted_at",
		"created_at",
		"updated_at",
	];

	/** primary is the primary key columns. */
	public static $primary = ["id"];

	/** stamps is the timestamp columns, which are written null when empty. */
	public static $stamps = ["deleted_at", "created_at", "updated_at"];
	/** ID */
	var $id = "";
	/** Workspace ID */
	var $workspace_id = "";
	/** Project ID */
	var $project_id = "";
	/** Folder */
	var $folder = "";
	/** Kind */
	var $kind = "";
	/** Title */
	var $title = "";
	/** User ID */
	var $user_id = "";
	/** User Name */
	var $user_name = "";
	/** Agent */
	var $agent = "";
	/** State */
	var $state = "";
	/** Run ID */
	var $run_id = "";
	/** About Run ID */
	var $about_run_id = "";
	/** About Workflow Run ID */
	var $about_workflow_run_id = "";
	/** Origin */
	var $origin = "";
	/** Area */
	var $area = "";
	/** Fork Of */
	var $fork_of = "";
	/** Report Markdown */
	var $report_markdown = "";
	/** Deleted At */
	var $deleted_at = "";
	/** Created At */
	var $created_at = "";
	/** Updated At */
	var $updated_at = "";

	static function TABLE() {
		return "thread";
	}

	function __construct($row = []) {
		$this->id = \Task\Row::text($row, "id");
		$this->workspace_id = \Task\Row::text($row, "workspace_id");
		$this->project_id = \Task\Row::text($row, "project_id");
		$this->folder = \Task\Row::text($row, "folder");
		$this->kind = \Task\Row::text($row, "kind");
		$this->title = \Task\Row::text($row, "title");
		$this->user_id = \Task\Row::text($row, "user_id");
		$this->user_name = \Task\Row::text($row, "user_name");
		$this->agent = \Task\Row::text($row, "agent");
		$this->state = \Task\Row::text($row, "state");
		$this->run_id = \Task\Row::text($row, "run_id");
		$this->about_run_id = \Task\Row::text($row, "about_run_id");
		$this->about_workflow_run_id = \Task\Row::text($row, "about_workflow_run_id");
		$this->origin = \Task\Row::text($row, "origin");
		$this->area = \Task\Row::text($row, "area");
		$this->fork_of = \Task\Row::text($row, "fork_of");
		$this->report_markdown = \Task\Row::text($row, "report_markdown");
		$this->deleted_at = \Task\Row::stamp($row, "deleted_at");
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
	/** getWorkspaceId is Workspace ID. */
	function getWorkspaceId() {
		return $this->workspace_id;
	}

	/** setWorkspaceId sets Workspace ID. */
	function setWorkspaceId($value) {
		$this->workspace_id = $value;

		return $this;
	}
	/** getProjectId is Project ID. */
	function getProjectId() {
		return $this->project_id;
	}

	/** setProjectId sets Project ID. */
	function setProjectId($value) {
		$this->project_id = $value;

		return $this;
	}
	/** getFolder is Folder. */
	function getFolder() {
		return $this->folder;
	}

	/** setFolder sets Folder. */
	function setFolder($value) {
		$this->folder = $value;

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
	/** getTitle is Title. */
	function getTitle() {
		return $this->title;
	}

	/** setTitle sets Title. */
	function setTitle($value) {
		$this->title = $value;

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
	/** getAgent is Agent. */
	function getAgent() {
		return $this->agent;
	}

	/** setAgent sets Agent. */
	function setAgent($value) {
		$this->agent = $value;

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
	/** getAboutRunId is About Run ID. */
	function getAboutRunId() {
		return $this->about_run_id;
	}

	/** setAboutRunId sets About Run ID. */
	function setAboutRunId($value) {
		$this->about_run_id = $value;

		return $this;
	}
	/** getAboutWorkflowRunId is About Workflow Run ID. */
	function getAboutWorkflowRunId() {
		return $this->about_workflow_run_id;
	}

	/** setAboutWorkflowRunId sets About Workflow Run ID. */
	function setAboutWorkflowRunId($value) {
		$this->about_workflow_run_id = $value;

		return $this;
	}
	/** getOrigin is Origin. */
	function getOrigin() {
		return $this->origin;
	}

	/** setOrigin sets Origin. */
	function setOrigin($value) {
		$this->origin = $value;

		return $this;
	}
	/** getArea is Area. */
	function getArea() {
		return $this->area;
	}

	/** setArea sets Area. */
	function setArea($value) {
		$this->area = $value;

		return $this;
	}
	/** getForkOf is Fork Of. */
	function getForkOf() {
		return $this->fork_of;
	}

	/** setForkOf sets Fork Of. */
	function setForkOf($value) {
		$this->fork_of = $value;

		return $this;
	}
	/** getReportMarkdown is Report Markdown. */
	function getReportMarkdown() {
		return $this->report_markdown;
	}

	/** setReportMarkdown sets Report Markdown. */
	function setReportMarkdown($value) {
		$this->report_markdown = $value;

		return $this;
	}
	/** getDeletedAt is Deleted At. */
	function getDeletedAt() {
		return $this->deleted_at;
	}

	/** setDeletedAt sets Deleted At. */
	function setDeletedAt($value) {
		$this->deleted_at = $value;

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
			$out[] = new Thread($row);
		}

		return $out;
	}
}
