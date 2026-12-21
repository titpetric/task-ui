<?php

namespace Task\Threads;

// Conversation is one thread as the pane reads it: its title, the messages,
// the agent picker, the reply box and the actions.
//
// Both the thread's own page and the right-hand pane of the Threads page read
// this one scope, so a swap of the pane and a reload of the page draw the same
// conversation and enforce the same permissions.
class Conversation {
	/** MISSING is what a pane says for a thread that is not there. */
	static function MISSING() {
		return "No thread with that ID. Someone may have deleted it.";
	}

	/** TITLE is how much of the opening a page heading shows. */
	static function TITLE() {
		return 72;
	}

	/** view is one thread as pane.tpl reads it, or an error the pane shows. */
	static function view($note, $chrome, $store, $split = false) {
		$prompt = \Task\Note::isPrompt($note);

		if ($prompt && (!$chrome->allowed("prompt/view") || !\Task\Note::seesPlace($chrome, $note->getDir()))) {
			return ["error" => \Task\View::REFUSED() . \Task\View::GRANTED()];
		}

		if (!$prompt && !\Task\Note::isChat($note) && !$chrome->allowed("note/view")) {
			return ["error" => \Task\View::REFUSED() . \Task\View::GRANTED()];
		}

		$chat = \Task\Note::isChat($note);
		$userID = $chrome->user === null ? "" : $chrome->user->getID();
		$member = $chat && $store->participant($note->getId(), $userID);

		if ($chat && !$member && !\Task\User::admin($chrome->user)) {
			return ["error" => self::MISSING()];
		}

		$replies = $store->replies([$note->getId()]);
		$under = isset($replies[$note->getId()]) ? $replies[$note->getId()] : [];
		$title = self::title($note, $under);
		$fork = self::fork($note, $store);
		$events = $store->events($note->getId());
		$work = Work::byQuestion($events, $chrome);
		$usage = Work::usage($events);
		$users = new \Task\User;
		$agentNames = [];

		foreach ($users->agents() as $user) {
			$agentNames[] = $user->getName();
		}

		$agent = $note->getAgent();

		if ($agent === "" && $prompt) {
			$agent = \Task\Agent::defaultName($chrome->db);

			if ($agent === "") {
				$agent = count($agentNames) > 0 ? $agentNames[0] : "claude";
			}
		}

		$menu = self::menu($note, $chrome);
		$pick = !$chat && count($agentNames) > 0 && $note->getState() !== \Task\Note::WORKING() && ($chrome->name() === $note->getUserName() || \Task\User::admin($chrome->user));
		$head = new \Task\Head($title);
		$head->menu($menu->data());
		$seen = new \Task\Seen($chrome);
		$status = self::status($note, $work, $chrome, $under);
		$live = $store->session($note->getId());
		$meta = self::meta($note, $agent, $chat);

		if ($live === "active") {
			$meta .= " · live";
		}

		$pane = [
			"id" => $note->getId(),
			"href" => \Task\Route::href("/threads"),
			"title" => $title,
			"head" => $head->data(),
			"head_view" => [
				"id" => $note->getId(),
				"title" => $title,
				"fork" => $fork,
				"meta" => $meta,
				"usage" => $usage["label"],
				"agents" => $agentNames,
				"agent" => $agent,
				"can_pick" => $pick,
				"menu" => $menu->data(),
			],
			"status" => $status,
			"split" => $split,
			"channel" => $note->getChannel(),
			"chat_thread" => $chat,
			"prompt" => $prompt,
			"last_event" => $store->lastEvent($note->getId()),
			"messages" => Talk::messages($note, $under, $chrome, $seen, $work, self::answers($note, $under, $work), $status),
			"agent" => $agent,
			"agent_names" => $agentNames,
			"pick_agent" => $pick,
			"editor" => self::field(),
			"replies" => $chat ? $member && $chrome->allowed("note/edit") : ($prompt ? $chrome->allowed("prompt/edit") : $chrome->allowed("note/edit")),
			"mic" => $chrome->allowed("note/edit"),
		];
		$pane["composer"] = \Task\Composer::reply($pane);

		return $pane;
	}

	/** title is a thread's opening as a heading: its first line, cut short. */
	static function title($note, $replies) {
		$opening = trim(Talk::opening($note, $replies));
		$lines = preg_split('/\r\n|\n|\r/', $opening);
		$first = isset($lines[0]) && $lines[0] !== "" ? $lines[0] : $opening;
		$first = preg_replace('/^#{1,6}\s+/', "", $first);

		return \Task\Note::excerpt($first, self::TITLE());
	}

	/** fork is the thread this one branched out of, as pane.tpl links back to it, or null. */
	static function fork($note, $store) {
		if ($note->getForkOf() === "") {
			return null;
		}

		$parent = $store->get($note->getForkOf());

		if ($parent === null) {
			return null;
		}

		$replies = $store->replies([$parent->getId()]);
		$under = isset($replies[$parent->getId()]) ? $replies[$parent->getId()] : [];

		return [
			"id" => $parent->getId(),
			"title" => self::title($parent, $under),
			"href" => \Task\Route::href("/threads/" . $parent->getId()),
		];
	}

	/** meta is the line under a title: what the thread is, where, and its state. */
	static function meta($note, $agent, $chat) {
		$parts = [];

		if ($chat) {
			$parts[] = "chat";
		} elseif (\Task\Note::isPrompt($note)) {
			$parts[] = "prompt";
		} else {
			$parts[] = "note";
		}

		if ($note->getDir() !== "") {
			$parts[] = $note->getDir();
		}

		if ($agent !== "" && !$chat) {
			$parts[] = "@" . $agent;
		}

		if ($note->getState() !== "") {
			$parts[] = $note->getState();
		}

		return implode(" · ", $parts);
	}

	/** answers is the reply each run wrote, by run ID. */
	static function answers($note, $replies, $work) {
		$started = [];
		$last = [];

		foreach ($work as $runs) {
			foreach ($runs as $run) {
				if ($run["id"] !== "" && $run["question"] !== "") {
					$started[$run["id"]] = $run["question"];
				}
			}
		}

		foreach ($replies as $index => $reply) {
			if ($reply->getRunId() !== "") {
				$last[$reply->getRunId()] = $index;
			}
		}

		$out = [];

		foreach ($replies as $index => $reply) {
			$run = $reply->getRunId();

			if ($run === "") {
				continue;
			}

			$question = isset($started[$run]) ? $started[$run] : "";
			$marked = $reply->getParentId() !== "" && $reply->getAgent() !== "";
			$own = $run === $note->getRunId() ? $reply->getId() !== $note->getId() : $last[$run] === $index;

			if ($marked || ($question !== "" && $reply->getId() !== $question) || $own) {
				$out[$run] = $reply->getId();
			}
		}

		return $out;
	}

	/** status is the pinned line of a working thread, with the run it may end. */
	static function status($note, $work, $chrome, $replies = []) {
		if ($note->getState() !== \Task\Note::WORKING()) {
			return [
				"working" => false,
				"label" => "",
				"state" => "",
				"started" => "",
				"run" => "",
				"agents" => [],
				"can_end" => false,
			];
		}

		$label = "Working";
		$state = "working";
		$id = "";
		$agents = [];

		foreach ($work as $runs) {
			foreach ($runs as $run) {
				if ($run["id"] !== "") {
					$id = $run["id"];
					$agents = $run["agents"];
				}

				if (($run["status"]["body"] ?? "") !== "") {
					$label = $run["status"]["body"];
					$state = ($run["status"]["state"] ?? "") !== "" ? $run["status"]["state"] : "working";
				}
			}
		}

		if ($id === "") {
			$id = $note->getRunId();

			foreach ($replies as $reply) {
				if ($reply->getRunId() !== "") {
					$id = $reply->getRunId();
				}
			}
		}

		$runs = new \Task\Runs\Runs;
		$row = $runs->get($id);
		$started = $row === null ? "" : \Task\Run::started($row->getStartedAt());

		if ($started === "") {
			$at = \Task\Clock::parse($note->getUpdatedAt());
			$started = $at === null ? "" : (string)$at->unixMilli();
		}

		return [
			"working" => true,
			"label" => $label,
			"state" => $state,
			"started" => $started,
			"run" => $id,
			"agents" => $agents,
			"can_end" => $row !== null && !\Task\Run::ended($row->getState()) && \Task\Run::canEnd($chrome, $row),
		];
	}

	/** menu is the thread's own actions: a thread is deleted, never rewritten. */
	static function menu($note, $chrome) {
		$menu = new \Task\Menu("Actions on this thread");
		$menu->whenDanger(\Task\Note::deletes($note, $chrome) && $note->getState() !== \Task\Note::WORKING(), "trash", "Delete", [
			"data-delete" => "/api/threads/" . $note->getId(),
			"data-confirm" => "Delete this thread and every message in it? It leaves every listing; nobody reads it again.",
			"data-confirm-ok" => "Delete",
			"data-next" => \Task\Route::href("/threads"),
		]);

		return $menu;
	}

	/** field is the box under the conversation, as components/editor.tpl reads it. */
	static function field() {
		return \Task\Composer::field(["placeholder" => "Reply in this thread..."]);
	}
}
