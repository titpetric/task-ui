<?php

namespace Task\Settings;

// Models reads the model_resource table and the model resource keys kept in
// secret rows.
class Models {
	var $db;

	function __construct($db = null) {
		$this->db = $db === null ? \Task\DB::reader() : $db;
	}

	/** providers are the endpoints a profile offers, by id. */
	static function providers() {
		return [
			"" => "Instance default",
			"anthropic" => "Anthropic",
			"openrouter" => "OpenRouter",
			"openai" => "OpenAI-compatible",
		];
	}

	/** resourceProviders are the endpoints a model resource offers, by id. */
	static function resourceProviders() {
		return [
			"anthropic" => "Anthropic",
			"openrouter" => "OpenRouter",
			"openai" => "OpenAI-compatible",
			"openapi" => "OpenAPI",
		];
	}

	/** resources is every model resource by name. */
	function resources() {
		return \Task\Model\ModelResource::rows($this->db->get_all("SELECT * FROM model_resource ORDER BY name, id"));
	}

	/** resource is one model resource by ID, or null. */
	function resource($id) {
		$row = $this->db->get("SELECT * FROM model_resource WHERE id = ?", $id);

		if (!is_array($row)) {
			return null;
		}

		return new \Task\Model\ModelResource($row);
	}

	/**
	 * keyed is the ID of every model resource with a stored API key, by ID.
	 * integration/store.go stores the key in scope model:<id> as api_key.
	 */
	function keyed() {
		$out = [];
		$prefix = rtrim(\Task\Secret::MODEL(), "%");

		foreach ($this->db->get_all("SELECT scope FROM secret WHERE scope LIKE ? AND name = ?", \Task\Secret::MODEL(), "api_key") as $row) {
			$scope = \Task\Row::text($row, "scope");
			$out[substr($scope, strlen($prefix))] = true;
		}

		return $out;
	}
}
