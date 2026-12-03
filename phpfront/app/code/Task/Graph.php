<?php

namespace Task;

// Graph is the force graph of one pipeline file: the file, its targets and
// what each target runs or calls.
//
// The nodes and links are the browser's input, as JSON; the labels and the
// used-from counts are computed here, once, so the script draws what it is given.
class Graph {
	/** KINDS are the sources whose targets are a graph: the two pipeline conventions. */
	const KINDS = ["atkins", "task"];

	/** of is one graph per pipeline source of a Jobs table. */
	static function of($groups, $workspaces) {
		$out = [];

		foreach ($groups as $group) {
			if (!Row::flag($group, "targets") || !in_array(Row::text($group, "kind"), self::KINDS, true)) {
				continue;
			}

			$out[] = self::graph($group, $workspaces);
		}

		return $out;
	}

	/** graph is one source's file and jobs as nodes, links and the counts the drawing labels them with. */
	static function graph($group, $workspaces) {
		$folder = Row::items($group, "folder");
		$id = Row::text($folder, "id");
		$dir = Row::text($group, "dir");
		$where = $dir === "" ? Row::text($folder, "rel") : $dir;
		$kind = Row::text($group, "kind");
		$source = Row::text($group, "source");
		$label = Control::kindName($kind) . " | " . Folders::nameOf($id) . ($where === "" ? "" : "/" . $where);
		$nodes = [
			[
				"id" => "file",
				"label" => $label,
				"sub" => $source,
				"kind" => "file",
				"href" => "",
				"used" => 0,
				"standalone" => false,
			],
		];
		$links = [];
		$at = [];
		$jobs = [];

		foreach (Row::items($group, "jobs") as $index => $job) {
			$node = "j" . $index;
			$job_id = Row::text($job, "id");
			$job_dir = Row::text($job, "dir");
			$href = Route::href(Route::placeHref($id, $job_dir === "" ? $dir : $job_dir, $workspaces) . "/" . $job_id);
			$jobs[$node] = count($nodes);
			$nodes[] = [
				"id" => $node,
				"label" => Control::shortName($job_id, Row::text($job, "name")),
				"sub" => "",
				"kind" => "job",
				"href" => $href,
				"used" => 0,
				"standalone" => false,
			];

			foreach (self::keys($job) as $key) {
				if (!isset($at[$key])) {
					$at[$key] = $node;
				}
			}

			$links[] = [
				"source" => "file",
				"target" => $node,
				"kind" => "root",
			];
		}

		$seen = [];
		$external = [];

		foreach (Row::items($group, "jobs") as $index => $job) {
			foreach (["depends", "invokes"] as $key) {
				foreach (Row::items($job, $key) as $dep) {
					$target = self::target($dep, $at);

					if ($target === null) {
						$text = Row::text($dep, "text");
						if (!isset($external[$text])) {
							$external[$text] = "x" . count($nodes);
							$nodes[] = [
								"id" => $external[$text],
								"label" => $text,
								"sub" => "not listed",
								"kind" => "external",
								"href" => "",
								"used" => 0,
								"standalone" => false,
							];
						}

						$target = $external[$text];
					}

					$from = "j" . $index;
					if ($target === $from || isset($seen[$from . ">" . $target])) {
						continue;
					}

					$seen[$from . ">" . $target] = true;
					$links[] = [
						"source" => $from,
						"target" => $target,
						"kind" => "invoke",
					];
					$at_job = isset($jobs[$target]) ? $jobs[$target] : null;

					if ($at_job !== null) {
						$nodes[$at_job]["used"]++;
					}
				}
			}
		}

		foreach ($jobs as $at_job) {
			$nodes[$at_job]["standalone"] = $nodes[$at_job]["used"] === 0;
			$nodes[$at_job]["sub"] = $nodes[$at_job]["used"] === 0 ? "standalone" : "used from " . $nodes[$at_job]["used"] . " job" . ($nodes[$at_job]["used"] === 1 ? "" : "s");
		}

		$data = [
			"label" => $label,
			"file" => $source,
			"nodes" => $nodes,
			"links" => $links,
		];
		$json = str_replace(["&", "'", "<", ">"], ["&amp;", "&#39;", "&lt;", "&gt;"], json_encode($data));

		return $data + ["json" => $json];
	}

	/** keys are the names a dependency may use for a job: its ID, its name and its aliases. */
	static function keys($job) {
		$out = [Row::text($job, "id"), Row::text($job, "name")];

		foreach (Row::items($job, "aliases") as $alias) {
			$out[] = (string)$alias;
		}

		return $out;
	}

	/** target is the node a dependency names, null for one this source does not list. */
	static function target($dep, $at) {
		foreach (["id", "name", "text"] as $key) {
			$value = Row::text($dep, $key);

			if ($value !== "" && isset($at[$value])) {
				return $at[$value];
			}
		}

		return null;
	}
}
