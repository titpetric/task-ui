<?php

// Loaded ahead of every fixture, so a fixture names the class it is about.
//
// The host calls arrive as stubs/host.php, whose answers are statics a fixture
// writes: the real ones are Go and no fixture runs under them.
//
// stubs/fixture.php builds the shapes those statics hold, so a fixture names
// the keys its assertions turn on and no more.

require "ext/autoload.php";
require "code/modules.php";
require "stubs/host.php";
require "stubs/module.php";
require "stubs/fixture.php";

/** seed_note writes a note row into a thread and its opening comment, or into a reply. */
function seed_note($db, $row) {
	$id = (string)$row["id"];
	$parent = (string)($row["parent_id"] ?? "");
	$channel = (string)($row["channel"] ?? "notes");
	$body = (string)($row["body"] ?? "");
	$created = (string)($row["created_at"] ?? "");

	if ($parent === "") {
		$kind = "note";

		if ($channel === "chat") {
			$kind = "chat";
		} elseif (($row["about_workflow_run_id"] ?? "") !== "") {
			$kind = "workflow";
		} elseif (($row["about_run_id"] ?? "") !== "") {
			$kind = "run";
		} elseif (($row["workspace_id"] ?? "") !== "") {
			$kind = "prompt";
		}

		$db->replace("thread", [
			"id" => $id,
			"workspace_id" => (string)($row["workspace_id"] ?? ""),
			"project_id" => "",
			"folder" => (string)($row["dir"] ?? ""),
			"kind" => $kind,
			"title" => mb_substr(trim(explode("\n", $body, 2)[0]), 0, 80),
			"user_id" => (string)($row["user_id"] ?? ""),
			"user_name" => (string)($row["user_name"] ?? ""),
			"agent" => (string)($row["agent"] ?? ""),
			"state" => (string)($row["state"] ?? ""),
			"run_id" => (string)($row["run_id"] ?? ""),
			"about_run_id" => (string)($row["about_run_id"] ?? ""),
			"about_workflow_run_id" => (string)($row["about_workflow_run_id"] ?? ""),
			"origin" => (string)($row["origin"] ?? ""),
			"area" => (string)($row["area"] ?? ""),
			"fork_of" => (string)($row["fork_of"] ?? ""),
			"report_markdown" => "",
			"deleted_at" => ($row["deleted_at"] ?? "") === "" ? null : $row["deleted_at"],
			"created_at" => $created,
			"updated_at" => (string)($row["updated_at"] ?? $created),
		]);
	}

	$db->replace("comment", [
		"id" => $id,
		"thread_id" => $parent === "" ? $id : $parent,
		"user_id" => (string)($row["user_id"] ?? ""),
		"user_name" => (string)($row["user_name"] ?? ""),
		"body" => $body,
		"mentions" => (string)($row["mentions"] ?? ""),
		"spoken" => (string)($row["spoken"] ?? ""),
		"audio_path" => (string)($row["audio_path"] ?? ""),
		"state" => $parent === "" ? "" : (string)($row["state"] ?? ""),
		"run_id" => $parent === "" ? "" : (string)($row["run_id"] ?? ""),
		"agent" => (string)($row["agent"] ?? ""),
		"edited_at" => (string)($row["edited_at"] ?? ""),
		"created_at" => $created,
	]);
}

/** seed_event writes a note event into the comment it names, by the note's ID. */
function seed_event($db, $row) {
	$db->replace("comment_event", [
		"id" => (string)$row["id"],
		"comment_id" => (string)($row["note_id"] ?? ""),
		"run_id" => (string)($row["run_id"] ?? ""),
		"question_id" => (string)($row["question_id"] ?? ""),
		"seq" => (int)($row["seq"] ?? 0),
		"kind" => (string)($row["kind"] ?? ""),
		"tool_id" => (string)($row["tool_id"] ?? ""),
		"body" => (string)($row["body"] ?? ""),
		"data" => (string)($row["data"] ?? ""),
		"created_at" => (string)($row["created_at"] ?? ""),
	]);
}

/** seed_participant writes a note participant into the thread it names, by the note's ID. */
function seed_participant($db, $row) {
	$db->replace("thread_participant", [
		"thread_id" => (string)($row["note_id"] ?? ""),
		"user_id" => (string)($row["user_id"] ?? ""),
		"user_name" => (string)($row["user_name"] ?? ""),
		"last_read_at" => (string)($row["last_read_at"] ?? ""),
		"created_at" => (string)($row["created_at"] ?? ""),
	]);
}
