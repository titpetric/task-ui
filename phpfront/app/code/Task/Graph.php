<?php

namespace Task;

// Graph is the force graph of a place: every pipeline file it runs under, the
// jobs of each, and what each job depends on or calls.
//
// The nodes and links are the browser's input, as JSON. One graph holds every
// file, so the drawing is one canvas and not one per source; each job carries
// its steps, which the script expands under it as the second level. The files
// block is the mobile view: the default job first, then the rest, the way a
// button that acts on the workflow names them.
class Graph {
	/** KINDS are the sources whose targets are a graph: the two pipeline conventions. */
	static function KINDS() {
		return ["atkins", "task"];
	}

	/** SHOWN is how many actions a workflow's button prints before the [...]. */
	static function SHOWN() {
		return 4;
	}

	/** KNOWN are the prefixes whose actions task-ui gives a place of their own. */
	static function KNOWN() {
		return [
			"bench",
			"ci",
			"compose",
			"db",
			"docker",
			"gen",
			"go",
			"mdox",
			"release",
			"sca",
			"test",
		];
	}

	/** of is the one graph of a place's pipeline sources, or none for a place with none. */
	static function of($groups, $workspaces, $access = null) {
		$data = self::merge($groups, $workspaces, $access);

		if ($data === null) {
			return [];
		}

		$json = str_replace(["&", "'", "<", ">"], ["&amp;", "&#39;", "&lt;", "&gt;"], json_encode($data));

		return [$data + ["json" => $json]];
	}

	/** graph is one source's file and jobs as its own graph, for a caller that names a group. */
	static function graph($group, $workspaces, $access = null) {
		$data = self::merge([$group], $workspaces, $access);

		if ($data === null) {
			return [];
		}

		$folder = Row::items($group, "folder");
		$id = Row::text($folder, "id");
		$dir = Row::text($group, "dir");
		$where = $dir === "" ? Row::text($folder, "rel") : $dir;

		$data["label"] = Control::kindName(Row::text($group, "kind")) . " | " . Folders::nameOf($id) . ($where === "" ? "" : "/" . $where);
		$data["file"] = Row::text($group, "source");
		$json = str_replace(["&", "'", "<", ">"], ["&amp;", "&#39;", "&lt;", "&gt;"], json_encode($data));

		return $data + ["json" => $json];
	}

	/** merge reads every eligible group into one graph: a job node per target and its invokes. */
	static function merge($groups, $workspaces, $access = null) {
		$nodes = [];
		$links = [];
		$files = [];
		$parts = [];

		foreach ($groups as $index => $group) {
			if (!Row::flag($group, "targets") || !in_array(Row::text($group, "kind"), self::KINDS(), true)) {
				continue;
			}

			$part = self::part($group, "f" . $index, $workspaces, $nodes, $links, $files, $access);

			$parts[] = $part;
		}

		if (count($parts) === 0) {
			return null;
		}

		$used = [];
		$seen = [];
		$drawn = [];

		foreach ($nodes as $node) {
			if ($node["kind"] === "job" && $node["job"] !== "") {
				$drawn[$node["job"]] = $node["id"];
			}
		}

		foreach ($parts as $part) {
			foreach (Row::items($part["group"], "jobs") as $index => $job) {
				$from = $part["jobs"]["j" . $index];

				foreach (["depends", "invokes"] as $key) {
					foreach (Row::items($job, $key) as $dep) {
						$target = self::target($dep, $part["at"], $drawn);

						if ($target === null) {
							$text = Row::text($dep, "text");

							if (!isset($part["external"][$text])) {
								$part["external"][$text] = "x" . count($nodes);
								$nodes[] = self::node($part["external"][$text], $text, "not listed", "external", "");
							}

							$target = $part["external"][$text];
						}

						if ($target === $from || isset($seen[$from . ">" . $target])) {
							continue;
						}

						$seen[$from . ">" . $target] = true;
						$links[] = [
							"source" => $from,
							"target" => $target,
							"kind" => "invoke",
						];
						$used[$target] = isset($used[$target]) ? $used[$target] + 1 : 1;
					}
				}
			}
		}

		foreach ($nodes as $index => $node) {
			if ($node["kind"] !== "job") {
				continue;
			}

			$count = isset($used[$node["id"]]) ? $used[$node["id"]] : 0;
			$nodes[$index]["used"] = $count;

			if ($count > 0) {
				$nodes[$index]["sub"] = "used from " . $count . " job" . ($count === 1 ? "" : "s");
			} elseif ($node["default"]) {
				$nodes[$index]["sub"] = "default";
			} else {
				$nodes[$index]["sub"] = "standalone";
				$nodes[$index]["standalone"] = true;
			}
		}

		return [
			"label" => "pipelines",
			"file" => "",
			"nodes" => $nodes,
			"links" => $links,
			"files" => array_values($files),
		];
	}

	/** part is one source's jobs, placed in the merged graph. */
	static function part($group, $file, $workspaces, &$nodes, &$links, &$files, $access = null) {
		$folder = Row::items($group, "folder");
		$folder_id = Row::text($folder, "id");
		$dir = Row::text($group, "dir");
		$where = $dir === "" ? Row::text($folder, "rel") : $dir;
		$kind = Row::text($group, "kind");
		$source = Row::text($group, "source");
		$title = Control::kindName($kind) . " | " . Folders::nameOf($folder_id) . ($where === "" ? "" : "/" . $where);
		$page = Route::href(Route::folderHref($folder_id, $workspaces));
		$part = [
			"group" => $group,
			"at" => [],
			"jobs" => [],
			"external" => [],
		];
		$list = [];

		foreach (Row::items($group, "jobs") as $index => $job) {
			$node = "j" . count($nodes);
			$job_id = Row::text($job, "id");
			$job_dir = Row::text($job, "dir");
			$href = Route::href(Route::placeHref($folder_id, $job_dir === "" ? $dir : $job_dir, $workspaces) . "/" . $job_id);
			$default = self::isDefault($job_id);
			$steps = [];

			foreach (Row::items($job, "steps") as $step) {
				$steps[] = (string)$step;
			}

			$part["jobs"]["j" . $index] = $node;
			$target = self::node($node, $job_id, "", "job", $href);
			$target["steps"] = $steps;
			$target["default"] = $default;
			$target["file"] = $file;
			$target["job"] = $job_id;
			$target["folder"] = $folder_id;
			$target["dir"] = $job_dir;
			$target["can"] = $access === null ? true : Folders::allows($access, $folder, $job);
			$target["confirm"] = Row::text($job, "confirm");
			$target["args"] = Row::text($job, "args_command");
			$target["what"] = Control::what($folder, $job);
			$nodes[] = $target;

			foreach (self::keys($job) as $key) {
				if (!isset($part["at"][$key])) {
					$part["at"][$key] = $node;
				}
			}

			$list[] = [
				"id" => $job_id,
				"label" => Control::shortName($job_id, Row::text($job, "name")),
				"href" => $href,
				"default" => $default,
				"steps" => $steps,
			];
		}

		usort($list, function($one, $other) {
			if ($one["default"] !== $other["default"]) {
				return $one["default"] ? -1 : 1;
			}

			return strcmp($one["id"], $other["id"]);
		});

		$items = self::actions($list);
		$files[] = [
			"id" => $file,
			"name" => Folders::nameOf($folder_id),
			"title" => $title,
			"file" => $source,
			"href" => $page,
			"jobs" => $list,
			"shown" => array_slice($items, 0, self::SHOWN()),
			"more" => array_slice($items, self::SHOWN()),
		];

		return $part;
	}

	/** node is one node of the drawing, every key the script reads. */
	static function node($id, $label, $sub, $kind, $href) {
		return [
			"id" => $id,
			"label" => $label,
			"sub" => $sub,
			"kind" => $kind,
			"href" => $href,
			"used" => 0,
			"standalone" => false,
			"file" => "",
			"job" => "",
			"folder" => "",
			"dir" => "",
			"can" => false,
			"confirm" => "",
			"args" => "",
			"what" => "",
			"steps" => [],
			"default" => false,
		];
	}

	/**
	 * actions is a workflow's jobs as a tree: the default job first, then the
	 * jobs without a colon, then one group per prefix, its jobs under it.
	 */
	static function actions($jobs) {
		$out = [];
		$leaves = [];
		$groups = [];

		foreach ($jobs as $job) {
			$cut = strpos($job["id"], ":");

			if ($cut === false) {
				$leaves[] = self::action($job["label"], $job, []);
				continue;
			}

			$prefix = substr($job["id"], 0, $cut);
			$groups[$prefix][] = self::action(substr($job["id"], $cut + 1), $job, []);
		}

		usort($leaves, function($one, $other) {
			if ($one["default"] !== $other["default"]) {
				return $one["default"] ? -1 : 1;
			}

			return strcmp($one["label"], $other["label"]);
		});

		foreach ($leaves as $leaf) {
			$out[] = $leaf;
		}

		ksort($groups);

		foreach ($groups as $prefix => $children) {
			$out[] = self::action($prefix, $children[0], $children, in_array($prefix, self::KNOWN(), true));
		}

		return $out;
	}

	/** action is one button entry: its label, its link, the classes it draws and the children a colon names. */
	static function action($label, $job, $children, $known = false) {
		$class = "pipeline-item" . ($job["default"] ? " default" : "") . ($known ? " known" : "");
		$css = "pipeline-action" . ($job["default"] ? " default" : "") . ($known ? " known" : "");

		return [
			"label" => $label,
			"href" => $job["href"],
			"default" => $job["default"],
			"known" => $known,
			"class" => $class,
			"css" => $css,
			"children" => $children,
		];
	}

	/** isDefault reports a job the workflow runs with no name. */
	static function isDefault($id) {
		return $id === "default" || substr($id, -8) === ":default";
	}

	/** keys are the names a dependency may use for a job: its ID, its name and its aliases. */
	static function keys($job) {
		$out = [Row::text($job, "id"), Row::text($job, "name")];

		foreach (Row::items($job, "aliases") as $alias) {
			$out[] = (string)$alias;
		}

		return $out;
	}

	/** target is the node a dependency names, null when this drawing does not hold it. */
	static function target($dep, $at, $drawn = []) {
		if (Row::flag($dep, "found")) {
			$id = Row::text($dep, "id");

			return $id !== "" && isset($drawn[$id]) ? $drawn[$id] : null;
		}

		foreach (["id", "name", "text"] as $key) {
			$value = Row::text($dep, $key);

			if ($value !== "" && isset($at[$value])) {
				return $at[$value];
			}
		}

		return null;
	}
}
