<?php

namespace Task\User;

// Agents reads the user_agent_profile table: one agent user's harness, endpoint
// and system prompt, and the user marked the default agent.
class Agents {
	var $db;

	function __construct($db = null) {
		$this->db = $db === null ? \Task\DB::reader() : $db;
	}

	/** get is a user's profile, or null. */
	function get($userID) {
		$row = $this->db->get("SELECT * FROM user_agent_profile WHERE user_id = ?", $userID);

		if (!is_array($row)) {
			return null;
		}

		return new \Task\Model\UserAgentProfile($row);
	}

	/** defaultUser is the user marked the default agent, or null. */
	function defaultUser() {
		$row = $this->db->get("SELECT u.* FROM user u JOIN user_agent_profile a ON a.user_id = u.id WHERE a.default_agent = 1 AND u.agent_reply = 1 AND u.mcp = 1 LIMIT 1");

		if (!is_array($row)) {
			return null;
		}

		return new \Task\Model\User($row);
	}

	/** defaultName is the default agent's name, "" when none is marked. */
	function defaultName() {
		$user = $this->defaultUser();

		return $user === null ? "" : $user->getName();
	}
}
