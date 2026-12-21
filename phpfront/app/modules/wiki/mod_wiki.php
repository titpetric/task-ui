<?php

// @route GET /w/{workspace}/wiki
// @route GET /w/{workspace}/wiki/{rest...}

require "ext/autoload.php";

// mod_wiki is a workspace's agent-written wiki under agent-data/wiki: the
// pages, newest first, and one page rendered as markdown.
//
// The pages are read only here. They are files of the workspace's context
// repository, written by the agents that work in it and edited through the
// file editor, which commits the change as the reader.
class mod_wiki implements Module {
	/** LEAD is the sentence under the heading of the list. */
	static function LEAD() {
		return "The agent-written knowledge base of this workspace. Each page is a file under <code>agent-data/wiki</code>, versioned with the workspace's context.";
	}

	/** NONE is the line of a workspace with no pages yet. */
	static function NONE() {
		return "No pages yet. An agent writes one as it learns the workspace.";
	}

	/** ROOT is the directory under agent-data the pages are in. */
	static function ROOT() {
		return "wiki";
	}

	/** SIZE bounds one page, in bytes. */
	static function SIZE() {
		return 1048576;
	}

	function name() {
		return "wiki";
	}

	function title() {
		return "Wiki";
	}

	function icon() {
		return "note";
	}

	function serve() {
		$chrome = new Task\Chrome;
		$view = new Task\View($this, $chrome);

		if (!$chrome->allowed("workspace/view")) {
			$view->refused();

			return;
		}

		if ($chrome->requireWorkspace($view) === null) {
			return;
		}

		$folder = $chrome->workspace();
		$id = Task\Workspace::homeId($folder);
		$rest = self::rest();

		if ($rest !== "") {
			$this->page($chrome, $view, $folder, $id, $rest);

			return;
		}

		$this->index($chrome, $view, $folder, $id);
	}

	/** index is the list of a workspace's pages. */
	function index($chrome, $view, $folder, $id) {
		$workspaces = $chrome->workspaces();
		$chrome->heading("Wiki", [
			["text" => Task\Route::crumbName($folder), "href" => Task\Route::scoped("/")],
			["text" => "Wiki", "href" => ""],
		]);
		$head = new Task\Head("Wiki", self::LEAD());
		$view->page([
			"head" => $head->data(),
			"pages" => self::pages(Task\Host::listing($id, self::ROOT(), []), $id, $workspaces, $folder),
			"none" => self::NONE(),
		], "wiki.tpl");
	}

	/** page renders one page of the wiki. */
	function page($chrome, $view, $folder, $id, $rest) {
		if (!self::valid($rest)) {
			$view->missing("No wiki page at " . $rest . ".");

			return;
		}

		$body = Task\Host::read($id, self::ROOT() . "/" . $rest);

		if ($body === "" || strlen($body) > self::SIZE()) {
			$view->missing("No wiki page at " . $rest . ".");

			return;
		}

		$title = self::title($body, $rest);
		$workspaces = $chrome->workspaces();
		$dir = Task\Host::folderDir($id, $workspaces);
		$git = Task\Host::checkout($dir);
		$chrome->heading($title, [
			["text" => Task\Route::crumbName($folder), "href" => Task\Route::scoped("/")],
			[
				"text" => "Wiki",
				"href" => Task\Route::href("/w/" . $folder . "/" . self::ROOT()),
			],
			["text" => $rest, "href" => ""],
		]);
		$head = new Task\Head($title);
		$view->page([
			"head" => $head->data(),
			"body" => Task\Host::markdown(self::relink($body, "/w/" . $folder . "/wiki/"), ""),
			"path" => $rest,
			"git" => $git,
			"back" => Task\Route::href("/w/" . $folder . "/" . self::ROOT()),
		], "wiki.tpl");
	}

	/** rest is the page path a wiki URL names, "" for the list. */
	static function rest() {
		$segments = Task\Route::segments();

		if (count($segments) < 3 || $segments[0] !== "w" || $segments[2] !== self::ROOT()) {
			return "";
		}

		return implode("/", array_slice($segments, 3));
	}

	/** valid reports a page path that names a markdown file and no directory outside the wiki. */
	static function valid($rest) {
		if (strtolower(substr($rest, -3)) !== ".md" || strpos($rest, "..") !== false) {
			return false;
		}

		return preg_match('#^[A-Za-z0-9._/-]+$#', $rest) === 1 && strpos($rest, "//") === false;
	}

	/** title is the page's first heading, else the path without its extension. */
	static function title($src, $rest) {
		foreach (preg_split('/[\r\n]+/', $src) as $line) {
			$line = trim($line);

			if (strpos($line, "# ") === 0) {
				return trim(substr($line, 2));
			}

			if ($line !== "") {
				break;
			}
		}

		return preg_replace('/\.md$/i', "", $rest);
	}

	/**
	 * relink points the relative links of a page at the wiki: a link to another
	 * page, or to a file beside it, keeps working under /w/<workspace>/wiki.
	 * An absolute or a scheme link is left as it is.
	 */
	static function relink($src, $prefix) {
		return preg_replace_callback('/\]\(([^)\s]+)\)/', function($found) use ($prefix) {
			$href = $found[1];

			if ($href === "" || $href[0] === "/" || $href[0] === "#" || preg_match('#^[a-z][a-z0-9+.-]*:#i', $href)) {
				return $found[0];
			}

			return "](" . $prefix . $href . ")";
		}, $src);
	}

	/**
	 * pages is the markdown files of a wiki directory and the directories
	 * inside it, each a row of the table, README first and the rest by path.
	 */
	static function pages($entries, $id, $workspaces, $folder, $sub = "") {
		$out = [];

		foreach ($entries as $entry) {
			$name = Task\Row::text($entry, "name");
			$path = $sub === "" ? $name : $sub . "/" . $name;

			if (Task\Row::flag($entry, "dir")) {
				foreach (self::pages(Task\Host::listing($id, self::ROOT() . "/" . $path, []), $id, $workspaces, $folder, $path) as $row) {
					$out[] = $row;
				}

				continue;
			}

			if (strtolower(substr($name, -3)) !== ".md") {
				continue;
			}

			$stamp = Task\Row::text($entry, "mod_time");
			$out[] = [
				"name" => preg_replace('/\.md$/i', "", $path),
				"path" => $path,
				"href" => Task\Route::href("/w/" . $folder . "/" . self::ROOT() . "/" . $path),
				"size" => Task\Size::bytes(Task\Row::number($entry, "size")),
				"stamp" => Task\Clock::read($stamp),
				"ago" => Task\Clock::ago($stamp),
				"readme" => strcasecmp($path, "README.md") === 0,
			];
		}

		usort($out, function($one, $other) {
			if ($one["readme"] !== $other["readme"]) {
				return $one["readme"] ? -1 : 1;
			}

			return strcasecmp($one["path"], $other["path"]);
		});

		return $out;
	}
}

if (PHP_SAPI === "http") {
	$mod = new mod_wiki;
	$mod->serve();
}
