<?php

namespace Task;

// User reads and writes the user table, and answers what a row of it means:
// the role it acts with, the folders it sees, the initials the header draws.
//
// The row behaviour sits here rather than on Task\Model\User because the
// runtime merges no methods into a generated class: there is no trait and no
// inheritance, so one class owns the table and its rows.
class User {
	/** ADMIN, RUNNER and VIEWER are the roles. */

	/**
	 * ROLES is every role, most permissive first: model.Roles().
	 *
	 * The permission matrix draws a column per role and the setup trail counts
	 * them, so the list has one owner here rather than a number written out
	 * beside a matrix that grew a column.
	 *
	 * The three are written out and not self::ADMIN: a const array holding
	 * self:: resolves it against the class that reads the const, so
	 * mod_settings::ADMIN is what Task\User::ROLES asks for there. See
	 * docs/todo-correction.md.
	 */

	/** ASSIGNABLE is the roles the role picker offers. */
	var $db;

	/** store is the settings module, which owns the table. */
	var $store;

	static function ADMIN() {
		return "admin";
	}

	static function RUNNER() {
		return "runner";
	}

	static function VIEWER() {
		return "viewer";
	}

	static function ROLES() {
		return ["admin", "runner", "viewer"];
	}

	static function ASSIGNABLE() {
		return ["admin", "runner", "viewer"];
	}

	function __construct($db = null) {
		$this->db = $db === null ? DB::reader() : $db;
		$this->store = new User\Users($this->db);
	}

	/** get is one user by ID, or null. */
	function get($id) {
		return $this->store->get($id);
	}

	/** byName is one user by name, or null. */
	function byName($name) {
		return $this->store->byName($name);
	}

	/** all is every user, by name. */
	function all() {
		return $this->store->all();
	}

	/** count is how many users there are. */
	function count() {
		return $this->store->count();
	}

	/** admins is how many users carry the admin flag. */
	function admins() {
		return $this->store->admins();
	}

	/** agents is every user an agent may reply as. */
	function agents() {
		return $this->store->agents();
	}

	/** roles is the role each user acts with, by name. */
	function roles() {
		$out = [];

		foreach ($this->all() as $user) {
			$out[$user->getName()] = self::role($user);
		}

		return $out;
	}

	/** access is what a user may do, from the role's policy and the user's own. */
	function access($user) {
		if ($user === null || self::admin($user)) {
			return new Access($user);
		}

		$policies = new Settings\Policies($this->db);
		$role = $policies->policy(Policy::ROLE(), $user->getRole());
		$own = $policies->policy(Policy::USER(), $user->getName());

		return new Access($user, $role, $own);
	}

	/** admin reports whether a row is an admin, by the flag or the role. */
	static function admin($user) {
		return $user !== null && ($user->getAdmin() || $user->getRole() === self::ADMIN());
	}

	/** role is the role a row acts with: admin for an admin, else its column. */
	static function role($user) {
		if ($user === null) {
			return "";
		}

		return self::admin($user) ? self::ADMIN() : $user->getRole();
	}

	/** folders is the folders a row may see; an empty list means every one. */
	static function folders($user) {
		return $user === null ? [] : Text::items($user->getFolders());
	}

	/** sees reports whether a row may see a folder. */
	static function sees($user, $folder) {
		if ($user === null) {
			return false;
		}

		$list = self::folders($user);

		return count($list) === 0 || in_array($folder, $list, true);
	}

	/**
	 * seesArtifact reports whether a row may see one artifact.
	 *
	 * An artifact with neither a run nor a folder was written into the tree
	 * over MCP or the API and belongs to no place, so everyone signed in sees
	 * it. Any other is its folder's, and the folders a row sees decide it.
	 */
	static function seesArtifact($user, $artifact) {
		if ($user === null || $artifact === null) {
			return false;
		}

		if ($artifact->getRunId() === "" && $artifact->getFolder() === "") {
			return true;
		}

		return self::sees($user, $artifact->getFolder());
	}

	/** listed reports whether both allow lists let a row run a job. */
	static function listed($user, $folderAllow = [], $jobAllow = []) {
		return $user !== null && self::onList($user, $folderAllow) && self::onList($user, $jobAllow);
	}

	/** initials are the one or two letters an avatar draws for a row. */
	static function initials($user) {
		return $user === null ? "?" : Who::initials($user->getName());
	}

	/**
	 * options is the users a select picks a run's user from, as
	 * components/user-options.tpl writes them: the name, the role, the
	 * instance SSH keys the user's runs get for a script to read, and what
	 * the option says about them. The keys are the map Key::ofUsers()
	 * answers, of user name to key names.
	 */
	static function options($users, $keys) {
		$out = [];

		foreach ($users as $user) {
			$name = $user->getName();
			$names = isset($keys[$name]) ? $keys[$name] : [];

			$out[] = [
				"name" => $name,
				"role" => self::role($user),
				"keys" => implode(" ", $names),
				"said" => count($names) > 0 ? "keys: " . implode(", ", $names) : "no keys",
			];
		}

		return $out;
	}

	/** onList reports whether an empty list, or one naming the row or its role. */
	static function onList($user, $list) {
		if (!is_array($list) || count($list) === 0) {
			return true;
		}

		return in_array($user->getName(), $list, true) || in_array(self::role($user), $list, true);
	}
}
