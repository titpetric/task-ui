<?php

namespace Task;

// Composer is the one box that sends a message: a question to Claude, a note
// on the board or a chat message. The page says where it posts and which
// fields it has, and components/composer.tpl draws it.
class Composer {
	/** ASK and NOTE are the two ways the Threads box starts a thread. */
	static function ASK() {
		return "ask";
	}

	static function NOTE() {
		return "note";
	}

	/** field is the markdown box components/editor.tpl draws, with the caller's own laid over it. */
	static function field($over = []) {
		return array_merge([
			"name" => "body",
			"value" => "",
			"rows" => 2,
			"label" => "A reply",
			"placeholder" => "",
			"mentions" => true,
			"toolbar" => "inline",
		], $over);
	}

	/** reply is the box under a conversation, in the mode its thread takes. */
	static function reply($pane) {
		$mode = self::NOTE();

		if ($pane["chat_thread"]) {
			$mode = "chat";
		} elseif (!empty($pane["prompt"])) {
			$mode = self::ASK();
		}

		return self::scope($mode, $pane["editor"], [
			"id" => $pane["id"],
			"parent" => $pane["id"],
			"channel" => $pane["channel"],
			"mic" => $pane["mic"],
			"pane" => $pane["split"],
			"next" => Route::href("/threads/" . Route::pathEscape($pane["id"])),
		]);
	}

	/** places is the workspaces and projects a prompt may name, as the picker lists them. */
	static function places($chrome) {
		$seen = [];

		foreach ($chrome->folders() as $folder) {
			$seen[Row::text($folder, "id")] = true;
		}

		$places = [];
		$workspaces = new Workspace($chrome->db);
		$projects = new Project($chrome->db);

		foreach (array_merge($workspaces->folders(), $projects->folders()) as $folder) {
			if (isset($seen[$folder]) && !in_array($folder, $places, true)) {
				$places[] = $folder;
			}
		}

		return $places;
	}

	/** blank is the Threads box that starts a thread: one prompt, an agent, a place and a microphone. */
	static function blank($chrome, $agent, $folder = null) {
		$agents = Prompt::agents($chrome);

		if ($folder === null) {
			$folder = $chrome->workspace();
		}

		if ($folder === "") {
			$folder = Route::INTERNAL();
		}

		return self::scope(self::ASK(), Prompt::field("what should we work on?"), [
			"places" => self::places($chrome),
			"agents" => $agents["names"],
			"agent" => $agent === "" ? $agents["current"] : $agent,
			"folder" => $folder,
			"place" => $folder === Route::INTERNAL() ? "" : $folder,
			"show_place" => true,
			"mic" => true,
			"origin" => "threads",
		]);
	}

	/** prompt is a page's prompt box, from the scope Task\Prompt builds. */
	static function prompt($panel) {
		$place = [
			"folder" => "",
			"dir" => "",
			"run" => "",
			"area" => "",
		];

		foreach ($panel["fields"] as $field) {
			if (isset($place[$field["name"]])) {
				$place[$field["name"]] = $field["value"];
			}
		}

		return self::scope(self::ASK(), $panel["editor"], [
			"id" => "{id}",
			"agents" => $panel["agents"],
			"agent" => $panel["agent"],
			"folder" => $place["folder"],
			"dir" => $place["dir"],
			"run" => $place["run"],
			"area" => $place["area"],
			"url" => $panel["api"],
			"origin" => $panel["origin"],
			"next" => $panel["next"],
		]);
	}

	/** scope is the composer's fields, with the caller's own laid over them. */
	static function scope($mode, $editor, $over = []) {
		return array_merge([
			"mode" => $mode,
			"modes" => [],
			"editor" => $editor,
			"agents" => [],
			"agent" => "",
			"id" => "",
			"parent" => "",
			"channel" => "note",
			"folder" => "",
			"dir" => "",
			"run" => "",
			"origin" => "",
			"area" => "",
			"place" => "",
			"places" => [],
			"show_place" => false,
			"mic" => false,
			"pane" => false,
			"url" => Prompt::API(),
			"next" => "",
		], $over);
	}
}
