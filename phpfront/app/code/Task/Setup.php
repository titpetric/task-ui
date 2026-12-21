<?php

namespace Task;

// Setup is the settings in the order an instance is set up in: the steps the
// Settings page lists, and the trail at the foot of each step's page that
// names the one being read.
//
// The order, the prose and the permission that opens each step are
// frontend/view/setup_step.go's. They are a constant table no binding
// carries, so they are written here; keep them in step with that file.
class Setup {
	/** The steps, by name, as a page names the one it is reading. */
	static function INSTANCE() {
		return "Instance";
	}

	static function RETENTION() {
		return "Data retention";
	}

	static function TELEMETRY() {
		return "Telemetry";
	}

	static function KEYS() {
		return "Keys";
	}

	static function SECRETS() {
		return "Secrets";
	}

	static function INTEGRATIONS() {
		return "Integrations";
	}

	static function HARNESSES() {
		return "Harnesses";
	}

	static function MODELS() {
		return "Models";
	}

	static function USERS() {
		return "Users";
	}

	static function PERMISSIONS() {
		return "Permissions";
	}

	static function WORKFLOWS() {
		return "Workflows";
	}

	static function WORKSPACES() {
		return "Workspaces";
	}

	static function PROMPTS() {
		return "Prompts";
	}

	static function PROJECTS() {
		return "Projects";
	}

	static function SIDEBAR() {
		return "Sidebar";
	}

	/**
	 * order is every step in the order an admin sets an instance up in: the
	 * instance first and how long it keeps what it records, then the keys and
	 * the secrets they encrypt, the integrations, the users and what they may
	 * do, the workflows, and the workspaces and projects they run in.
	 *
	 * A step holds the page it opens, its sprite symbol, what the Settings
	 * page says it holds, and the permission that opens it. An empty rule is a
	 * step every reader of the settings opens.
	 */
	static function order() {
		return [
			[
				"name" => self::INSTANCE(),
				"href" => "/settings/instance",
				"icon" => "settings",
				"desc" => "The server's settings, from the environment.",
				"rule" => "",
			],
			[
				"name" => self::RETENTION(),
				"href" => "/settings/retention",
				"icon" => "clock",
				"desc" => "How long runs, recordings, threads, artifact history and the read log stay.",
				"rule" => "",
			],
			[
				"name" => self::TELEMETRY(),
				"href" => "/settings/telemetry",
				"icon" => "pulse",
				"desc" => "What the instance records of its own requests, and who reads the traces.",
				"rule" => "",
			],
			[
				"name" => self::KEYS(),
				"href" => "/settings/keys",
				"icon" => "key",
				"desc" => "The encryption key that stores the secrets, and the SSH keys that connect runs and git to hosts.",
				"rule" => "key/view",
			],
			[
				"name" => self::SECRETS(),
				"href" => "/settings/secrets",
				"icon" => "secret",
				"desc" => "Run environment variables and secrets, for every workspace or one.",
				"rule" => "secret/view",
			],
			[
				"name" => self::INTEGRATIONS(),
				"href" => "/settings/integrations",
				"icon" => "plug",
				"desc" => "Forgejo, Beszel, Speech to text and the model endpoints task-ui runs with.",
				"rule" => "integration/view",
			],
			[
				"name" => self::HARNESSES(),
				"href" => "/settings/harnesses",
				"icon" => "terminal",
				"desc" => "Agent CLIs task-ui runs, how each task is invoked and how a missing one is installed.",
				"rule" => "integration/view",
			],
			[
				"name" => self::MODELS(),
				"href" => "/settings/models",
				"icon" => "server",
				"desc" => "Model endpoints and the harness and model combinations agents run with.",
				"rule" => "integration/view",
			],
			[
				"name" => self::USERS(),
				"href" => "/settings/users",
				"icon" => "users",
				"desc" => "Who signs in, their role and folders.",
				"rule" => "user/view",
			],
			[
				"name" => self::PERMISSIONS(),
				"href" => "/settings/permissions",
				"icon" => "key",
				"desc" => "What each role may do.",
				"rule" => "user/view",
			],
			[
				"name" => self::WORKSPACES(),
				"href" => "/settings/workspaces",
				"icon" => "folder-open",
				"desc" => "Directories that hold projects and their tooling.",
				"rule" => "workspace/view",
			],
			[
				"name" => self::PROMPTS(),
				"href" => "/settings/prompts",
				"icon" => "file",
				"desc" => "The prompt files a run composes its context from.",
				"rule" => "prompt/view",
			],
		];
	}

	/**
	 * opens reports whether a reader may open a step. The steps with no rule
	 * of their own open for whoever sees any section of the settings, which is
	 * what the sidebar's own Settings row asks.
	 */
	static function opens($chrome, $rule) {
		if ($rule === "") {
			return Sidebar::settings($chrome->access);
		}

		return $chrome->allowed($rule);
	}

	/**
	 * steps are the steps the reader may open, numbered from 1 in the order
	 * they are set up in, the step the page is reading marked current.
	 *
	 * The links carry the prefix, as every link to a page of this application
	 * does.
	 */
	static function steps($chrome, $step = "") {
		$out = [];

		foreach (self::order() as $entry) {
			if (!self::opens($chrome, $entry["rule"])) {
				continue;
			}

			$entry["number"] = count($out) + 1;
			$entry["current"] = $entry["name"] === $step;
			$entry["href"] = Route::href($entry["href"]);
			$out[] = $entry;
		}

		return $out;
	}

	/**
	 * trail is the foot of a step's page: the step before it and the one after
	 * among those the reader may open, and every step as a trail.
	 *
	 * A reader with one step alone walks nowhere and draws none, and so does a
	 * page whose own step they may not open.
	 */
	static function trail($steps) {
		$count = count($steps);

		if ($count < 2) {
			return [];
		}

		foreach ($steps as $at => $step) {
			if (!$step["current"]) {
				continue;
			}

			$previous = $at > 0 ? $steps[$at - 1] : [];
			$next = $at + 1 < $count ? $steps[$at + 1] : [];

			return [
				"previous" => $previous,
				"next" => $next,
				"steps" => $steps,
			];
		}

		return [];
	}

	/** says how many of a thing a step holds: 1 key, 2 keys. */
	static function says($found, $one, $many) {
		if ($found === 1) {
			return $found . " " . $one;
		}

		return $found . " " . $many;
	}
}
