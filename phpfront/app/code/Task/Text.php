<?php

namespace Task;

// Text is the encoding a column carries where a column holds a list or a map:
// JSON, as model/list.go writes it.
class Text {
	/** items reads a JSON array column, an empty list for empty text. */
	static function items($text) {
		if (!is_string($text) || $text === "") {
			return [];
		}

		$found = json_decode($text, true);

		return is_array($found) ? $found : [];
	}

	/** encode writes a list back, never null, so the column holds an array. */
	static function encode($list) {
		return json_encode(is_array($list) ? array_values($list) : []);
	}

	/**
	 * object writes a map as a JSON object, its keys sorted, an empty one as
	 * {} and not as [].
	 *
	 * An empty array is both an empty list and an empty map here, and
	 * json_encode writes it as []; a Go map writes {} and marshals its keys in
	 * order. The body carries two such maps for the script that reads them, so
	 * the shape is the one the Go front end writes.
	 */
	static function object($map) {
		if (!is_array($map) || count($map) === 0) {
			return "{}";
		}

		ksort($map);

		return json_encode($map);
	}

	/** plain is a notice or error as one line of text, markup stripped and length bounded. */
	static function plain($text, $limit = 200) {
		$text = (string)$text;
		$text = preg_replace('/<(script|style)\b[^>]*>.*?<\/\1>/is', '', $text);
		$text = preg_replace('/<[^>]*>/', '', $text);
		$text = preg_replace('/[\x00-\x1F\x7F]+/', ' ', $text);
		$text = trim(preg_replace('/\s+/', ' ', $text));

		return mb_substr($text, 0, $limit);
	}

	/** map reads a JSON object of lists, such as a project's allow lists. */
	static function map($text) {
		if (!is_string($text) || $text === "") {
			return [];
		}

		$found = json_decode($text, true);

		return is_array($found) ? $found : [];
	}
}
