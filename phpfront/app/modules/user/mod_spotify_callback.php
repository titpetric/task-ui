<?php

// @route GET /api/integrations/spotify/callback

require "ext/autoload.php";

// mod_spotify_callback is where Spotify sends the browser back: a page that
// hands it on to the finish route from this origin, which the session cookie
// is kept from on the cross-site navigation Spotify makes.
//
// The page holds nothing and trusts nothing: it carries the code, the state
// and the error alone, each bounded, escaped where the markup holds it. The
// link and the meta refresh are the whole page; no script runs.
class mod_spotify_callback implements Module {
	/** FINISH is the route behind the Guard that completes the link in the session. */
	const FINISH = "/api/integrations/spotify/finish";

	/** FIELDS are what Spotify sends back, the only values the page carries on. */
	const FIELDS = ["code", "state", "error"];

	/** MAX is the longest value the page carries, as Go reads it. */
	const MAX = 2048;

	function name() {
		return "user";
	}

	function title() {
		return "Spotify";
	}

	function icon() {
		return "link";
	}

	function tables() {
		return [];
	}

	/** next is the finish route with the fields that fit, each one once. */
	static function next($query) {
		$kept = [];

		foreach (self::FIELDS as $name) {
			if (!isset($query[$name]) || !is_string($query[$name])) {
				continue;
			}

			if ($query[$name] === "" || strlen($query[$name]) > self::MAX) {
				continue;
			}

			$kept[$name] = $query[$name];
		}

		return self::FINISH . "?" . http_build_query($kept);
	}

	/** document is the page: a meta refresh and a link to next, and nothing else. */
	static function document($next) {
		$url = htmlspecialchars($next, ENT_QUOTES);

		return '<!doctype html><html><head><meta charset="utf-8"><meta name="referrer" content="no-referrer">' . '<meta http-equiv="refresh" content="0;url=' . $url . '"><title>Linking Spotify</title></head>' . '<body><p>Linking Spotify... <a href="' . $url . '">Continue</a></p></body></html>';
	}

	function serve() {
		$query = [];

		foreach (self::FIELDS as $name) {
			if (isset($_GET[$name])) {
				$query[$name] = $_GET[$name];
			}
		}

		header("Content-Type: text/html; charset=utf-8");
		header("Cache-Control: no-store");
		header("Referrer-Policy: no-referrer");
		header("X-Content-Type-Options: nosniff");
		echo self::document(self::next($query));
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_spotify_callback;
	$mod->serve();
}
