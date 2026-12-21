<?php

namespace Task;

// Note draws a note: the card of a thread, the replies under it, what an
// author wrote and who the body mentions.
//
// A note of a channel is a board note. A note with a workspace is a prompt,
// which belongs to the page the prompt was asked from and not to the board.
// The rows are the threads module's, in Task\Threads\Notes.
class Note {
	/** NOTES is the channel the board's own notes carry. */
	static function NOTES() {
		return Threads\Notes::NOTES();
	}

	/** CHAT is the channel a private chat thread carries. */
	static function CHAT() {
		return Threads\Notes::CHAT();
	}

	/** EXCERPT is how many characters of a note an excerpt keeps. */
	static function EXCERPT() {
		return 240;
	}

	/** WORKING is the state a note holds while the agent is in it. */
	static function WORKING() {
		return "working";
	}

	/** DONE is the state a note holds once the agent's run ended ok. */
	static function DONE() {
		return "done";
	}

	/** FAILED is the state a note holds where the agent's run ended badly. */
	static function FAILED() {
		return "failed";
	}

	/** CLAUDE is the name the replies to a prompt carry. */
	static function CLAUDE() {
		return "claude";
	}

	/**
	 * AREA_WORKFLOWS marks a prompt asked from the Workflows page, which builds
	 * or changes a workflow rather than asking about a place.
	 *
	 * An area is a page and not a folder, so the threads of one are read by the
	 * area and the place the prompt ran in is the folder its select picked.
	 */
	static function AREA_WORKFLOWS() {
		return "workflows";
	}

	/**
	 * MENTION matches @name at the start of a text or after a space or an
	 * opening mark: a user name of letters, digits, dot, dash or underscore.
	 *
	 * The second group is a colon right after the name with no space after it,
	 * which makes it a job ID such as @host:dev1 and no mention. "@claude:
	 * check" stays one.
	 */
	static function MENTION() {
		return '/(?:^|[\s(\[{,;])@([A-Za-z0-9][A-Za-z0-9._-]*)((?::\S)?)/';
	}

	/** ids is the IDs of the notes, which replies() names. */

	/**
	 * thread is one note with its replies, as the note component reads it.
	 *
	 * The board and a run's prompt box draw the same thread, Reply and all: a
	 * box with no form to ask a new question with still takes an answer under
	 * one already asked. No permission decides the field, because none decides
	 * it in Go either — note/edit is the API's and the Edit item's, and a
	 * reader without it is refused on the post and not before it.
	 *
	 * seen is a Task\Seen, which decides the run each card links.
	 */

	/**
	 * card is one note as the component reads it: the note on top of a thread,
	 * or a reply under it, with the menu of what the reader may do to it.
	 *
	 * The thread is the note on top, which decides what the reader edits: a
	 * reply an agent of the thread wrote is an answer and changes when its
	 * question runs again, so nobody rewrites it in place.
	 *
	 * The run the agent worked in is linked for a reader who sees that run,
	 * which seen answers; a card without one links nowhere. No seen links
	 * every run, which is what a page that has already narrowed its notes to
	 * runs of its own wants.
	 */

	/**
	 * edits reports whether the reader may rewrite a note of a thread where it
	 * stands: its author or an admin, with note/edit, and the agents' answers
	 * excepted.
	 */

	/** answered reports whether a reply is an answer of one of a thread's agents. */

	/**
	 * deletes reports whether the reader may remove a note and the replies
	 * under it: its author or an admin, with the permission of what it is.
	 */

	/**
	 * WRITTEN is the character references the renderer writes, and PLAIN what
	 * the source held where it wrote one.
	 *
	 * The two tables are read as one pair, so a line added to the one needs a
	 * line in the other. `&amp;` is last of all: `&amp;lt;` is the source's
	 * `&lt;` and not a `<`, so the ampersand is put back once the references
	 * that carry one are gone.
	 *
	 * The curly marks are smartypants', which the renderer runs: it writes
	 * them where the source held the plain ones, so turning each back is what
	 * the source said. A source that holds the curly character itself is not a
	 * reference and nothing here touches it.
	 */
	static function WRITTEN() {
		return [
			"&ldquo;",
			"&rdquo;",
			"&lsquo;",
			"&rsquo;",
			"&hellip;",
			"&mdash;",
			"&ndash;",
			"&quot;",
			"&#34;",
			"&#39;",
			"&lt;",
			"&gt;",
			"&amp;",
		];
	}

	static function PLAIN() {
		return ['"', '"', "'", "'", "...", "---", "--", '"', '"', "'", "<", ">", "&"];
	}

	/**
	 * FRACTION matches the markup smartypants writes a fraction as, which is
	 * three tags and a reference for what the source wrote as one word.
	 *
	 * It is put back before the tags come off, because a tag becomes a space
	 * and `1/2` would read as three words.
	 */
	static function FRACTION() {
		return '#<sup>([^<]*)</sup>&frasl;<sub>([^<]*)</sub>#';
	}

	static function ids($notes) {
		$out = [];

		foreach ($notes as $note) {
			$out[] = $note->getId();
		}

		return $out;
	}

	static function thread($note, $replies, $chrome, $seen = null) {
		$out = self::card($note, $chrome, $seen);

		$out["replies"] = [];

		$id = $note->getId();

		if (!isset($replies[$id])) {
			return $out;
		}

		foreach ($replies[$id] as $reply) {
			$out["replies"][] = self::card($reply, $chrome, $seen);
		}

		return $out;
	}

	static function card($note, $chrome, $seen = null) {
		$id = $note->getId();
		$author = $note->getUserName();
		$run = $note->getRunId();
		$reply = $note->getParentId() !== "";

		if ($seen !== null && !$seen->run($run)) {
			$run = "";
		}

		$what = $reply ? "reply" : "note";
		$menu = new Menu("Actions on the " . $what . " of " . $author);
		$menu->when($run !== "", "terminal", "Open its run", ["href" => Route::href("/runs/" . $run)]);
		$menu->whenDanger(self::deletes($note, $chrome), "trash", "Delete", [
			"data-delete" => "/api/threads/" . $id,
			"data-confirm" => $reply ? "Delete this reply of " . $author . "?" : "Delete the note of " . $author . " and its replies?",
			"data-confirm-ok" => "Delete",
			"data-next" => "reload",
		]);

		return [
			"id" => $id,
			"body" => $chrome->message($note->getBody(), $id),
			"raw" => $note->getBody(),
			"author" => $chrome->who()->of($author),
			"state" => $note->getState(),
			"working" => $note->getState() === self::WORKING(),
			"run" => $run,
			"short" => substr($run, 0, 8),
			"ago" => Clock::ago($note->getCreatedAt()),
			"stamp" => Clock::read($note->getCreatedAt()),
			"edited" => $note->getEditedAt() !== "",
			"editedStamp" => Clock::read($note->getEditedAt()),
			"menu" => $menu->data(),
			"editor" => self::field(),
		];
	}

	/** field is the Reply field of a card, as components/editor.tpl reads it. */
	static function field() {
		return Composer::field();
	}

	static function deletes($note, $chrome) {
		$path = self::isPrompt($note) && $note->getParentId() === "" ? "prompt/delete" : "note/delete";

		if ($chrome->user === null || !$chrome->allowed($path)) {
			return false;
		}

		return $note->getUserName() === $chrome->name() || User::admin($chrome->user);
	}

	/**
	 * excerpt is a note's body as the one line a profile's list draws: the
	 * words of its headings, its text, the labels of its links and its code,
	 * with the marks gone, cut to EXCERPT characters with an ellipsis.
	 *
	 * The marks come off by rendering the markdown and taking the text back out
	 * of the HTML, because the parser is the host's: a note reads the same in a
	 * profile's list as it does on the board. Every tag becomes a space, as two
	 * paragraphs are two words and not one, and the character references the
	 * renderer wrote are read back so the template escapes them once.
	 *
	 * What a tag carries is not text and does not survive this: the alt text of
	 * an image is dropped, which the Go page keeps. A note that spells a
	 * character reference in its source reads here as the character and there
	 * as the reference. Both are the cost of having no binding of the Go page's
	 * own excerpt; see docs/phpfront.md.
	 */
	static function excerpt($body, $max = self::EXCERPT()) {
		$html = Host::markdown($body);
		$whole = preg_replace(self::FRACTION(), '$1/$2', $html);
		$spaced = preg_replace('/<[^>]*>/', " ", $whole);
		$text = str_replace(self::WRITTEN(), self::PLAIN(), $spaced);
		$words = preg_split('/\s+/', $text, -1, PREG_SPLIT_NO_EMPTY);
		$line = implode(" ", $words);

		if (mb_strlen($line) <= $max) {
			return $line;
		}

		return rtrim(mb_substr($line, 0, $max), " ") . "…";
	}

	/** isPrompt reports whether a note is a prompt, which belongs to a page and not to the board. */
	static function isPrompt($note) {
		return $note->getWorkspaceId() !== "";
	}

	/** isChat reports whether a note is a private chat message. */
	static function isChat($note) {
		return $note->getChannel() === self::CHAT();
	}

	/** seesPlace reports whether a reader may read a thread asked in a place. */
	static function seesPlace($chrome, $place) {
		if ($place === Route::INTERNAL()) {
			return count(User::folders($chrome->user)) === 0;
		}

		return Route::heldHref($place, $chrome->folders(), $chrome->workspaces()) !== "";
	}

	/**
	 * answerers is the names of the agents that answer a thread, once each:
	 * claude on a prompt, every agent an instruction names, and none where no
	 * agent answers it.
	 *
	 * A message names several agents to split one request, and each of them
	 * replies, so a thread has as many answers as it has agents and no reader
	 * rewrites any of them.
	 *
	 * The agents are the users whose mentions run one, which
	 * Task\User::agents() answers.
	 */
	static function answerers($thread, $replies, $agents) {
		if (self::isPrompt($thread)) {
			return [self::CLAUDE()];
		}

		$out = self::agentsIn($thread->getUserName(), $thread->getBody(), $agents);

		foreach ($replies as $reply) {
			foreach (self::agentsIn($reply->getUserName(), $reply->getBody(), $agents) as $name) {
				if (!in_array($name, $out, true)) {
					$out[] = $name;
				}
			}
		}

		return $out;
	}

	/** agentsIn is the agents a text names, other than its own author, once each in the order the text names them. */
	static function agentsIn($author, $body, $agents) {
		$out = [];

		foreach (self::names($body) as $name) {
			if ($name === $author) {
				continue;
			}

			foreach ($agents as $agent) {
				if ($agent->getName() === $name && !in_array($name, $out, true)) {
					$out[] = $name;
				}
			}
		}

		return $out;
	}

	/**
	 * names is the users a text names with @, once each in the order the text
	 * names them, a trailing dot or dash dropped.
	 */
	static function names($body) {
		$out = [];
		// The match is its own statement. An out parameter written by a call
		// that is an operand of && is not visible to the operand after it, so
		// `preg_match_all(..., $found) && isset($found[1])` reads $found as
		// unset. See docs/todo-correction.md.
		$count = preg_match_all(self::MENTION(), $body, $found);

		if ($count < 1 || !isset($found[1])) {
			return $out;
		}

		foreach ($found[1] as $index => $name) {
			if ($found[2][$index] !== "") {
				continue;
			}

			$name = rtrim($name, ".-");

			if ($name !== "" && !in_array($name, $out, true)) {
				$out[] = $name;
			}
		}

		return $out;
	}

	/**
	 * mentions is the names a body names, as the column holds them: each one
	 * spaced, so a LIKE for "% name %" matches a whole name and not a prefix
	 * of one.
	 *
	 * The column is read off the body here and never handed in. A row whose
	 * column and body disagree is a note nobody is told about, and the only
	 * way to write one is to let a caller say.
	 */
	static function mentions($body) {
		$found = self::names($body);

		if (count($found) === 0) {
			return "";
		}

		return " " . implode(" ", $found) . " ";
	}
}
