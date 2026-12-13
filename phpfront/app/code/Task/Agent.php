<?php

namespace Task;

// Agent is the agent users' harnesses and endpoints, and the one marked the
// default: the agent a prompt starts as when it names none.
class Agent {
	/** HARNESSES are the agent CLIs a profile offers, by id. */
	const HARNESSES = [
		"claude" => "Claude Code",
		"pi" => "PI",
		"opencode" => "opencode",
		"herdr" => "herdr",
	];

	/** PROVIDERS are the endpoints a profile offers, by id. */
	const PROVIDERS = [
		"" => "Instance default",
		"anthropic" => "Anthropic",
		"openrouter" => "OpenRouter",
		"openai" => "OpenAI-compatible",
	];

	/** defaultName is the default agent's name, "" when none is marked. */
	static function defaultName($db = null) {
		$agents = new User\Agents($db);

		return $agents->defaultName();
	}
}
