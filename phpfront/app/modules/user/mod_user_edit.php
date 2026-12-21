<?php

// @route GET /users/{name}/edit

require "ext/autoload.php";

// The names are qualified and there is no use block: `phpscript fmt` inlines
// an alias and leaves the import behind, so a file writes what the formatter
// would leave.

// mod_user_edit holds the forms of one user: the role they act with, their
// agent harness, model and prompt, their SSH keys and their MCP access.
//
// It opens as the profile does, for your own page or with user/view, and then
// each block decides for itself what the reader may change: the role and MCP
// switch are an admin's to set, the agent profile and keys take user/edit, and
// a user's own MCP tokens are theirs once MCP is on.
//
// Nothing here writes. Every form puts to the API, which gates the change
// again, so a block drawn to a reader who may not change it is a block the API
// would refuse.
class mod_user_edit implements Module {
	/** LEAD is the sentence under the heading, which names the blocks. */
	const LEAD = "The role, agent, SSH keys and MCP access of %s.";

	/** NOBODY is what a name no row holds answers. */
	const NOBODY = "No user by that name.";

	function name() {
		return "user";
	}

	function title() {
		return "Profile";
	}

	function icon() {
		return "users";
	}

	function serve() {
		$chrome = new Task\Chrome;
		$view = new Task\View($this, $chrome);
		$name = Task\Route::param("name");
		$own = $name !== "" && $name === $chrome->name();

		if (!$own && !$chrome->allowed("user/view")) {
			$view->refused();

			return;
		}

		$users = new Task\User($chrome->db);
		$user = $users->byName($name);

		if ($user === null) {
			$view->missing(self::NOBODY);

			return;
		}

		$chrome->heading("Edit " . $name, $this->crumbs($chrome, $name));
		$roles = $this->roles($chrome, $user);
		$agent = $this->agent($chrome, $user);
		$view->page([
			"head" => $this->head($name),
			"name" => $name,
			"api" => "/api/users/" . $user->getId(),
			"next" => Task\Route::href("/users/" . $name . "/edit?notice=User+saved#agent"),
			"view" => Task\Route::href("/users/" . $name),
			"edits" => $roles["edits"] || ($agent["edits"] && $agent["is_agent"]),
			"roles" => $roles,
			"agent" => $agent,
			"keys" => $this->keys($chrome, $user, $own),
			"mcp" => $this->mcp($chrome, $user, $own),
		], "user_edit.tpl");
	}

	/**
	 * crumbs is the trail above the page: the user and then Edit for a reader
	 * who came to one user, and the path through the settings for one who may
	 * read the list of them.
	 */
	function crumbs($chrome, $name) {
		$profile = "/users/" . Task\Route::pathEscape($name);

		if (!$chrome->allowed("user/view")) {
			return [["text" => $name, "href" => $profile], ["text" => "Edit", "href" => ""]];
		}

		return [
			["text" => "Settings", "href" => "/settings"],
			["text" => "Users", "href" => "/settings/users"],
			["text" => $name, "href" => $profile],
			["text" => "Edit", "href" => ""],
		];
	}

	/** head is the page head: the heading, the lead and the way back to the profile. */
	function head($name) {
		$buttons = new Task\Buttons;
		$head = new Task\Head("Edit " . $name);
		$buttons->item("users", "View profile", ["href" => Task\Route::href("/users/" . $name)]);
		$head->said(sprintf(self::LEAD, $name));
		$head->buttons($buttons->data());

		return $head->data();
	}

	/**
	 * roles is the Role block: the admin, runner or viewer role and the two
	 * switches that let an agent act as the user.
	 *
	 * The form is an admin's alone, because what it sets is who may administer
	 * the instance; everybody else reads the same facts as a sentence.
	 */
	function roles($chrome, $user) {
		$name = $user->getName();
		$edits = Task\User::admin($chrome->user);
		$next = "/users/" . $name . "/edit?notice=Roles+saved#roles";
		$agents = new Task\User\Agents($chrome->db);
		$profile = $agents->get($user->getId());

		return [
			"edits" => $edits,
			"next" => Task\Route::href($next),
			"picker" => Task\RolePicker::field(Task\User::role($user)),
			"role" => Task\User::role($user),
			"reply" => $user->getAgentReply(),
			"default" => $profile !== null && $profile->getDefaultAgent(),
		];
	}

	/**
	 * agent is the Agent block: the harness and model resource the user's
	 * threads run with and the system prompt that says what the user is for.
	 *
	 * Only an agent user has one; anybody else reads the sentence that says
	 * which switches make one.
	 */
	function agent($chrome, $user) {
		$id = $user->getId();
		$name = $user->getName();
		$agents = new Task\User\Agents($chrome->db);
		$profile = $agents->get($id);
		$harness = $profile === null ? "claude" : $profile->getHarness();
		$modelID = $profile === null ? "" : $profile->getModelId();
		$resources = new Task\Settings\Models($chrome->db);
		$models = self::modelOptions($resources->resources(), $modelID);
		$modelName = "Instance default";

		foreach ($models as $option) {
			if ($option["selected"]) {
				$modelName = $option["label"];
			}
		}

		return [
			"edits" => $chrome->allowed("user/edit"),
			"is_agent" => $user->getAgentReply() && $user->getMcp(),
			"api" => "/api/users/" . $id . "/agent",
			"next" => Task\Route::href("/users/" . $name . "/edit?notice=Agent+saved#agent"),
			"harnesses" => Task\Agent::choices(Task\Agent::harnesses($chrome->db), $harness),
			"harness" => $harness,
			"models" => $models,
			"model_id" => $modelID,
			"model_name" => $modelName,
			"models_href" => $chrome->allowed("integration/view") ? Task\Route::href("/settings/models") : "",
			"harnesses_href" => $chrome->allowed("integration/view") ? Task\Route::href("/settings/harnesses") : "",
			"has_prompt" => $profile !== null && $profile->getSystemPrompt() !== "",
			"markdown" => Task\Composer::field([
				"name" => "system_prompt",
				"value" => $profile === null ? "" : $profile->getSystemPrompt(),
				"rows" => 20,
				"label" => "System prompt",
				"placeholder" => "You own the release pipeline. Read a request as an instruction to ...",
				"mentions" => false,
				"toolbar" => "full",
			]),
		];
	}

	/**
	 * keys is the SSH block: the user's own SSH keys and the system SSH keys
	 * their role or name grants, with the actions the reader may take.
	 */
	function keys($chrome, $user, $own) {
		if (!$own && !$chrome->allowed("key/view") && !$chrome->allowed("user/edit")) {
			return null;
		}

		$folder = Task\Key::folder();
		$dir = Task\Row::text($folder, "dir");
		$id = $user->getId();
		$name = $user->getName();
		$next = "/users/" . $name . "/edit";
		$personal = Task\Key::ofUserScope($folder["keys"], $id);
		$system = Task\Key::mine($folder["keys"], $user);
		$adds = $dir !== "" && ($own || $chrome->allowed("user/edit"));
		$buttons = new Task\Buttons(true);

		if ($adds) {
			$buttons->item("key", "Generate key", ["data-dialog-open" => "key-generate-dialog"]);
			$buttons->item("upload", "Upload key", ["data-dialog-open" => "key-upload-dialog"]);
		}

		return [
			"personal" => [
				"block" => [
					"title" => "User keys",
					"note" => "added for " . $name . ", in the agent of their runs",
					"empty" => count($personal) === 0 ? "No user key added for " . $name . " yet." : "",
					"buttons" => $buttons->data(),
				],
				"rows" => Task\Key::rows($chrome, $personal, $next, "", [
					"id" => $id,
					"name" => $name,
					"own" => $own,
				]),
			],
			"system" => [
				"block" => [
					"title" => "System keys",
					"note" => "instance SSH keys granted to " . $name . " by role or name",
					"empty" => count($system) === 0 ? "No system key granted to " . $name . " yet." : "",
					"buttons" => [],
				],
				"rows" => Task\Key::rows($chrome, $system, $next),
			],
			"dialogs" => $adds ? Task\Key::userDialogs($id, $name, $dir, $next) : [],
		];
	}

	/**
	 * mcp is the MCP access block: the tokens the user holds, one row each, as
	 * a page may say them, which is when each was made, when it runs out and
	 * when it last answered.
	 *
	 * Making one takes user/edit and the Provide TaskUI instance MCP flag; making and
	 * deleting take that or the tokens being your own. A token is never
	 * rotated: one is made and one is deleted, and a user holds as many as they
	 * name. Nothing here reads a token or its hash: a token exists once, in the
	 * answer to the POST that made it.
	 */
	function mcp($chrome, $user, $own) {
		$name = $user->getName();
		$id = $user->getId();
		$api = "/api/users/" . $id . "/mcp";
		$store = new Task\User\Tokens($chrome->db);
		$rows = $store->ofKind($id, Task\User\Tokens::MCP);
		$agent = $user->getMcp();
		$enable = $chrome->allowed("user/edit") && $agent;

		return [
			"name" => $name,
			"api" => $api,
			"user_api" => "/api/users/" . $id,
			"next" => Task\Route::href("/users/" . $name . "/edit?notice=MCP+access+saved#mcp"),
			"edits" => Task\User::admin($chrome->user),
			"done" => "/users/" . $name . "/edit?notice=MCP+token+made#mcp",
			"on" => count($rows) > 0,
			"agent" => $agent,
			"enable" => $enable,
			"manage" => $enable || ($own && count($rows) > 0),
			"tokens" => self::rows($rows, $api),
			"fill" => Task\User\Connect::TOKEN,
			"until" => Task\User\Connect::UNTIL,
			"named" => Task\User\Connect::NAMED,
			"add" => Task\User\Connect::add(Task\Route::site()),
			"settings" => Task\User\Connect::settings(Task\Route::site()),
		];
	}

	/** modelOptions are the model resources as select options, with the instance default first. */
	static function modelOptions($resources, $chosen) {
		$out = [
			[
				"value" => "",
				"label" => "Instance default",
				"selected" => $chosen === "",
			],
		];

		foreach ($resources as $resource) {
			$provider = $resource->getProvider();
			$model = $resource->getModel();
			$out[] = [
				"value" => $resource->getId(),
				"label" => $resource->getName() . " (" . $provider . ($model === "" ? "" : ", " . $model) . ")",
				"selected" => $resource->getId() === $chosen,
			];
		}

		return $out;
	}

	/** rows is one table row per token, each with the DELETE of its own. */
	static function rows($tokens, $api) {
		$out = [];

		foreach ($tokens as $token) {
			$created = $token->getCreatedAt();
			$expires = $token->getExpiresAt();
			$used = $token->getUsedAt();
			$out[] = [
				"name" => $token->getName(),
				"delete" => $api . "/" . $token->getId(),
				"created" => Task\Clock::ago($created),
				"createdAt" => Task\Clock::read($created),
				"expires" => $expires !== "",
				"expiresAt" => Task\Clock::read($expires),
				"expired" => Task\User\Tokens::expired($expires),
				"tone" => Task\User\Tokens::tone($expires),
				"used" => $used !== "",
				"usedAgo" => Task\Clock::ago($used),
				"usedAt" => Task\Clock::read($used),
			];
		}

		return $out;
	}
}

// The dispatch runs when a request is being served. A routed endpoint runs
// under the http SAPI and a fixture does not, so a fixture requires this file
// for the class and nothing answers.
if (PHP_SAPI === "http") {
	$mod = new mod_user_edit;
	$mod->serve();
}
