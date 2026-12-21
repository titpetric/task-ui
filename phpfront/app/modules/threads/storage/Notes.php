<?php

namespace Task\Threads;

// Notes reads and writes the thread and comment tables: the notes that start a
// thread, newest first, and the replies under them.
//
// A thread holds its opening comment, whose ID is the thread's, so the rows
// read back in the shape a note had: the thread's columns beside the
// comment's, the opening comment the note on top. A note of a channel is a
// board note; a note with a workspace is a prompt. What a page draws of one is
// Task\Note.
class Notes {
	/** NOTES is the channel the board's own notes carry. */

	/** CHAT is the channel a private chat thread carries. */

	/** LIVE is what a listing adds to its WHERE: a deleted thread is read by nothing. */

	/** LIMIT is how many threads the board lists. */

	/** PROMPTS is how many prompt threads a run page lists. */

	/** PROFILE is how many notes and prompts of a user a profile lists. */

	/** COLUMNS reads a thread's view of one comment, the opening comment when c.id is t.id. */

	/** FROM joins the comment to its thread, for COLUMNS. */
	var $db;

	/** workspace is the workspace the rows are read in, "" for the instance. */
	var $workspace;

	static function NOTES() {
		return "notes";
	}

	static function CHAT() {
		return "chat";
	}

	static function LIVE() {
		return "t.deleted_at IS NULL";
	}

	static function LIMIT() {
		return 100;
	}

	static function PROMPTS() {
		return 20;
	}

	static function PROFILE() {
		return 10;
	}

	static function COLUMNS() {
		return "c.id AS id,
		CASE WHEN t.kind = 'chat' THEN 'chat' ELSE 'notes' END AS channel,
		CASE WHEN c.id = t.id THEN '' ELSE c.thread_id END AS parent_id,
		c.user_id AS user_id, c.user_name AS user_name, c.body AS body, c.mentions AS mentions,
		CASE WHEN c.id = t.id THEN t.state ELSE c.state END AS state,
		CASE WHEN c.id = t.id THEN t.run_id ELSE c.run_id END AS run_id,
		c.created_at AS created_at,
		CASE WHEN c.id = t.id THEN t.updated_at ELSE c.created_at END AS updated_at,
		t.about_run_id AS about_run_id, t.about_workflow_run_id AS about_workflow_run_id,
		CASE WHEN c.id = t.id THEN t.agent ELSE c.agent END AS agent,
		t.area AS area, c.edited_at AS edited_at, t.fork_of AS fork_of, t.origin AS origin,
		t.deleted_at AS deleted_at, c.audio_path AS audio_path, c.spoken AS spoken,
		t.workspace_id AS workspace_id, t.folder AS dir";
	}

	static function FROM() {
		return " FROM comment c JOIN thread t ON t.id = c.thread_id";
	}

	function __construct($db = null, $workspace = null) {
		$this->db = $db === null ? \Task\DB::reader() : $db;
		$this->workspace = $workspace === null ? \Task\Scope::workspaceID($this->db) : $workspace;
	}

	/** scope narrows a query by the workspace, at the keyword the caller is at. */
	function scope($keyword) {
		if ($this->workspace === "") {
			return ["", []];
		}

		return [" " . $keyword . " t.workspace_id = ?", [$this->workspace]];
	}

	/** session returns a thread's Claude session state, empty when it has none. */
	function session($id) {
		$row = \Task\DB::row($this->db, "SELECT state FROM live_session WHERE thread_id = ?", [$id]);

		return $row === null ? "" : (string)$row["state"];
	}

	/** threads is the notes that start a thread of a channel, newest first. */
	function threads($channel, $limit = self::LIMIT()) {
		if ($channel === self::CHAT()) {
			return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.kind = ? AND " . self::LIVE() . " ORDER BY t.rowid DESC LIMIT ?", [self::CHAT(), $limit]));
		}

		$board = $this->workspace === "" ? "t.workspace_id = ''" : "t.workspace_id = ?";
		$args = [self::CHAT()];
		if ($this->workspace !== "") {
			$args[] = $this->workspace;
		}

		$args[] = $limit;

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.kind <> ? AND " . $board . " AND " . self::LIVE() . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/** timeline is every board thread, newest first; a chat is listed by chats(). */
	function timeline($limit = self::LIMIT()) {
		$board = $this->workspace === "" ? "t.workspace_id = ''" : "t.workspace_id = ?";
		$args = [self::CHAT()];
		if ($this->workspace !== "") {
			$args[] = $this->workspace;
		}

		$args[] = $limit;

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.kind <> ? AND " . $board . " AND " . self::LIVE() . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/**
	 * feed is every board thread and prompt, the one whose conversation moved
	 * last first, narrowed by a place and the directories under it, a user, a
	 * state, an origin or words of the body. A chat is listed by chats().
	 */
	function feed($filter = [], $limit = self::LIMIT()) {
		$where = "c.id = t.id";
		$args = [];

		if (($filter["dir"] ?? "") !== "") {
			$where .= " AND (t.folder = ? OR t.folder LIKE ?)";
			$args[] = $filter["dir"];
			$args[] = $filter["dir"] . "/%";
		}

		foreach ([
			"user" => "t.user_name",
			"state" => "t.state",
			"origin" => "t.origin",
		] as $key => $column) {
			if (($filter[$key] ?? "") === "") {
				continue;
			}

			$where .= " AND " . $column . " = ?";
			$args[] = $filter[$key];
		}

		if (($filter["q"] ?? "") !== "") {
			$where .= " AND c.body LIKE ?";
			$args[] = "%" . $filter["q"] . "%";
		}

		if (($filter["workspace_id"] ?? "") !== "") {
			$where .= " AND t.workspace_id = ?";
			$args[] = $filter["workspace_id"];
		} elseif ($this->workspace !== "") {
			$where .= " AND t.workspace_id = ?";
			$args[] = $this->workspace;
		} elseif (!empty($filter["board"])) {
			$where .= " AND t.workspace_id = ''";
		}

		$args[] = self::CHAT();
		$args[] = $limit;

		$sql = "SELECT " . self::COLUMNS() . ", COALESCE((SELECT MAX(r.created_at) FROM comment r WHERE r.thread_id = t.id AND r.id <> t.id), t.updated_at, t.created_at) AS last_at" . self::FROM() . " WHERE " . $where . " AND t.kind <> ? AND " . self::LIVE() . " ORDER BY last_at DESC, t.rowid DESC LIMIT ?";

		return \Task\Model\Note::rows(\Task\DB::all($this->db, $sql, $args));
	}

	/** live is the board threads and prompts the agent is working on, newest first. */
	function live($limit = self::LIMIT()) {
		list($where, $args) = $this->scope("AND");
		$args = array_merge([self::CHAT()], $args, [$limit]);

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.kind <> ? AND t.state IN ('open', 'working') AND " . self::LIVE() . $where . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/** recent is the live threads and the ones that moved in the last hour, newest first. */
	function recent($limit = self::LIMIT()) {
		list($where, $args) = $this->scope("AND");
		$args = array_merge([self::CHAT()], $args, [$limit]);

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.kind <> ? AND (t.state IN ('open', 'working') OR t.updated_at >= datetime('now', '-1 hour')) AND " . self::LIVE() . $where . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/**
	 * chats is the chat threads a user is in, newest message first, each with
	 * its peer, its last message and how much of it the user has not read.
	 */
	function chats($userID, $limit = self::LIMIT()) {
		return $this->db->get_all("SELECT p.thread_id AS id, p.last_read_at AS last_read_at,
			m.id AS last_id, m.user_id AS last_user_id, m.user_name AS last_user_name,
			m.body AS last_body, m.audio_path AS last_audio_path, m.created_at AS last_at,
			COALESCE((SELECT q.user_name FROM thread_participant q
				WHERE q.thread_id = p.thread_id AND q.user_id <> p.user_id
				ORDER BY q.created_at, q.user_id LIMIT 1), '') AS peer,
			(SELECT COUNT(*) FROM comment u
				WHERE u.thread_id = p.thread_id
				AND u.user_id <> p.user_id AND (p.last_read_at IS NULL OR u.created_at > p.last_read_at)) AS unread
			FROM thread_participant p
			JOIN thread n ON n.id = p.thread_id AND n.kind = ? AND n.deleted_at IS NULL
			JOIN comment m ON m.rowid = (SELECT MAX(rowid) FROM comment WHERE thread_id = p.thread_id)
			WHERE p.user_id = ?
			ORDER BY m.rowid DESC LIMIT ?", self::CHAT(), $userID, $limit);
	}

	/** participant reports whether a user is in a chat thread. */
	function participant($id, $userID) {
		return is_array($this->db->get("SELECT thread_id FROM thread_participant WHERE thread_id = ? AND user_id = ?", $id, $userID));
	}

	/** peer is the other user of a chat thread, or its first user for a reader who is not in it. */
	function peer($id, $userID) {
		foreach ($this->db->get_all("SELECT user_id, user_name FROM thread_participant WHERE thread_id = ? ORDER BY created_at, user_id", $id) as $row) {
			if ($row["user_id"] !== $userID) {
				return $row["user_name"];
			}
		}

		return "";
	}

	/** unread is how many messages in a chat thread a user has not read. */
	function unread($id, $userID) {
		$row = $this->db->get("SELECT COUNT(*) AS n FROM comment c
			JOIN thread t ON t.id = c.thread_id
			LEFT JOIN thread_participant p ON p.thread_id = ? AND p.user_id = ?
			WHERE c.thread_id = ? AND t.deleted_at IS NULL AND c.user_id <> ?
			AND (p.last_read_at IS NULL OR c.created_at > p.last_read_at)", $id, $userID, $id, $userID);

		return is_array($row) ? (int)$row["n"] : 0;
	}

	/** drop marks a thread deleted, which hides it from every listing. */
	function drop($id) {
		$now = \Task\Clock::stamp();
		$this->db->query("UPDATE thread SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL", $now, $now, $id);

		return true;
	}

	/**
	 * byUser is the board notes one user wrote, newest first, which a profile
	 * lists under Notes.
	 *
	 * The replies they wrote under someone else's note are not theirs to list:
	 * a profile lists threads, as the board does.
	 */
	function byUser($channel, $name, $limit = self::PROFILE()) {
		$board = $this->workspace === "" ? "t.workspace_id = ''" : "t.workspace_id = ?";
		$args = [self::CHAT()];
		if ($this->workspace !== "") {
			$args[] = $this->workspace;
		}

		$args[] = $name;
		$args[] = $limit;

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.kind <> ? AND " . $board . " AND t.user_name = ? AND " . self::LIVE() . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/** promptsByUser is the prompts one user asked, newest first. */
	function promptsByUser($name, $limit = self::PROFILE()) {
		list($where, $args) = $this->scope("AND");
		$args = array_merge([$name], $args, [$limit]);

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.workspace_id <> '' AND t.user_name = ? AND " . self::LIVE() . $where . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/** prompts is the prompt threads asked about one run, newest first. */
	function prompts($runID, $limit = self::PROMPTS()) {
		list($where, $args) = $this->scope("AND");
		$args = array_merge([$runID], $args, [$limit]);

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.workspace_id <> '' AND t.about_run_id = ? AND " . self::LIVE() . $where . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/** inPlace is the prompts asked from one directory, about no run and no area. */
	function inPlace($dir, $limit = self::PROMPTS()) {
		list($where, $args) = $this->scope("AND");
		$args = array_merge([$dir], $args, [$limit]);

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.workspace_id <> '' AND t.folder = ? AND " . self::LIVE() . " AND t.about_run_id = '' AND t.about_workflow_run_id = '' AND t.area = ''" . $where . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/** ofArea is the prompts asked from one page of the instance. */
	function ofArea($area, $limit = self::PROMPTS()) {
		list($where, $args) = $this->scope("AND");
		$args = array_merge([$area], $args, [$limit]);

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.workspace_id <> '' AND t.area = ? AND " . self::LIVE() . $where . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/** ofWorkflowRun is the prompts asked about one workflow run. */
	function ofWorkflowRun($runID, $limit = 5) {
		list($where, $args) = $this->scope("AND");
		$args = array_merge([$runID], $args, [$limit]);

		return \Task\Model\Note::rows(\Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.workspace_id <> '' AND t.about_workflow_run_id = ? AND " . self::LIVE() . $where . " ORDER BY t.rowid DESC LIMIT ?", $args));
	}

	/** promptsAbout is the prompts asked about many runs at once, newest first. */
	function promptsAbout($runIDs) {
		if (count($runIDs) === 0) {
			return [];
		}

		list($where, $args) = $this->scope("AND");
		$sql = "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND t.workspace_id <> '' AND " . self::LIVE() . " AND t.about_run_id IN (" . \Task\Row::placeholders($runIDs) . ")" . $where . " ORDER BY t.rowid DESC";

		return \Task\Model\Note::rows(\Task\DB::all($this->db, $sql, array_merge($runIDs, $args)));
	}

	/** get is one note by ID, or null for one that is gone. */
	function get($id) {
		list($where, $args) = $this->scope("AND");
		$row = \Task\DB::row($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = ? AND " . self::LIVE() . $where, array_merge([$id], $args));

		if (!is_array($row)) {
			return null;
		}

		return new \Task\Model\Note($row);
	}

	/** byRun is the thread a run belongs to, the parent for a reply's run. */
	function byRun($runID) {
		if ($runID === "") {
			return null;
		}

		list($where, $args) = $this->scope("AND");
		$row = \Task\DB::row($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.id = t.id AND (t.run_id = ? OR EXISTS (SELECT 1 FROM comment r WHERE r.thread_id = t.id AND r.run_id = ?)) AND " . self::LIVE() . $where . " ORDER BY t.rowid LIMIT 1", array_merge([$runID, $runID], $args));

		if (!is_array($row)) {
			return null;
		}

		return new \Task\Model\Note($row);
	}

	/** events is what each run of a thread did, oldest first, by question and run. */
	function events($id) {
		return $this->db->get_all("SELECT e.id AS id, COALESCE(c.thread_id, e.comment_id) AS note_id, e.run_id AS run_id, e.question_id AS question_id, e.seq AS seq, e.kind AS kind, e.tool_id AS tool_id, e.body AS body, e.data AS data, e.created_at AS created_at FROM comment_event e LEFT JOIN comment c ON c.id = e.comment_id WHERE COALESCE(c.thread_id, e.comment_id) = ? ORDER BY e.question_id, e.run_id, e.seq", $id);
	}

	/** runEvents is what one run did, oldest first. */
	function runEvents($runID) {
		return $this->db->get_all("SELECT e.id AS id, COALESCE(c.thread_id, e.comment_id) AS note_id, e.run_id AS run_id, e.question_id AS question_id, e.seq AS seq, e.kind AS kind, e.tool_id AS tool_id, e.body AS body, e.data AS data, e.created_at AS created_at FROM comment_event e LEFT JOIN comment c ON c.id = e.comment_id WHERE e.run_id = ? ORDER BY e.seq", $runID);
	}

	/** usage is what each thread read and wrote, and how many tools it called, by thread ID. */
	function usage($ids) {
		$out = [];

		if (count($ids) === 0) {
			return $out;
		}

		$rows = \Task\DB::all($this->db, "SELECT e.kind AS kind, e.data AS data, COALESCE(c.thread_id, e.comment_id) AS note_id FROM comment_event e LEFT JOIN comment c ON c.id = e.comment_id WHERE COALESCE(c.thread_id, e.comment_id) IN (" . \Task\Row::placeholders($ids) . ") AND e.kind IN ('tool_use', 'result')", $ids);

		foreach ($rows as $row) {
			$id = $row["note_id"];

			if (!isset($out[$id])) {
				$out[$id] = [
					"tools" => 0,
					"tokens" => 0,
					"cost" => 0,
				];
			}

			if ($row["kind"] === "tool_use") {
				$out[$id]["tools"] = $out[$id]["tools"] + 1;
				continue;
			}

			$data = json_decode((string)$row["data"], true);

			if (!is_array($data)) {
				continue;
			}

			$out[$id]["tokens"] = $out[$id]["tokens"] + (int)($data["input_tokens"] ?? 0) + (int)($data["cache_read_input_tokens"] ?? 0);
			$out[$id]["cost"] = $out[$id]["cost"] + (float)($data["cost_usd"] ?? 0);
		}

		return $out;
	}

	/** lastEvent is a thread's newest event ID, the stream's replay cursor. */
	function lastEvent($id) {
		$row = $this->db->get("SELECT e.id AS id FROM comment_event e LEFT JOIN comment c ON c.id = e.comment_id WHERE COALESCE(c.thread_id, e.comment_id) = ? ORDER BY e.rowid DESC LIMIT 1", $id);

		return is_array($row) && isset($row["id"]) ? (string)$row["id"] : "";
	}

	/** forget removes what each run of a thread did from every listing and every reader. */
	function forget($id) {
		$this->db->query("DELETE FROM comment_event WHERE comment_id = ? OR comment_id IN (SELECT id FROM comment WHERE thread_id = ?)", $id, $id);

		return true;
	}

	/** replies is the replies of many threads at once, oldest first, by thread. */
	function replies($ids) {
		$out = [];

		if (count($ids) === 0) {
			return $out;
		}

		$rows = \Task\DB::all($this->db, "SELECT " . self::COLUMNS() . self::FROM() . " WHERE c.thread_id IN (" . \Task\Row::placeholders($ids) . ") AND c.id <> c.thread_id AND " . self::LIVE() . " ORDER BY c.rowid", $ids);

		foreach (\Task\Model\Note::rows($rows) as $note) {
			$parent = $note->getParentId();

			if (!isset($out[$parent])) {
				$out[$parent] = [];
			}

			$out[$parent][] = $note;
		}

		return $out;
	}

	/**
	 * post writes a note, or a reply when the parent is named.
	 *
	 * A reply holds the thread of the note it sits under. A new note opens the
	 * thread, its ID the thread's, and the kind reads its channel.
	 */
	function post($user, $body, $parent = "") {
		$body = trim($body);
		$id = \Task\Id::make();
		$now = \Task\Clock::stamp();

		if ($parent === "") {
			$thread = new \Task\Model\Thread;
			$thread->setId($id);
			$thread->setKind("note");
			$thread->setTitle(self::title($body));
			$thread->setUserName($user);
			$thread->setCreatedAt($now);
			$thread->setUpdatedAt($now);

			$this->db->insert(\Task\Model\Thread::TABLE(), $thread->values());
		}

		$comment = new \Task\Model\Comment;
		$comment->setId($id);
		$comment->setThreadId($parent === "" ? $id : $parent);
		$comment->setUserName($user);
		$comment->setBody($body);
		$comment->setMentions(\Task\Note::mentions($body));
		$comment->setCreatedAt($now);

		$this->db->insert(\Task\Model\Comment::TABLE(), $comment->values());

		return $this->get($id);
	}

	/** title is the first line of a body, cut short, as a thread names itself. */
	static function title($body) {
		$line = explode("\n", $body, 2)[0];
		$line = trim($line);

		if (mb_strlen($line) > 80) {
			$line = trim(mb_substr($line, 0, 80));
		}

		return $line;
	}

	/** purge removes a note, every reply under it and their work, deleted or not. */
	function purge($id) {
		$this->forget($id);
		$this->db->query("DELETE FROM comment WHERE id = ? OR thread_id = ?", $id, $id);
		$this->db->query("DELETE FROM thread WHERE id = ?", $id);

		return true;
	}
}
