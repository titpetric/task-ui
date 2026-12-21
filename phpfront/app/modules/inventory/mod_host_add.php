<?php

// @route POST /w/{workspace}/inventory/hosts
// @route POST /inventory/hosts

require "ext/autoload.php";

// mod_host_add enters a machine in the inventory: the address ssh signs in to,
// and a name for the pages.
//
// task-ui signs in before the row is written, and an address no login reaches
// is refused with what it tried. A host of the inventory is a host task-ui can
// read over ssh and run a command on, and a row for a machine nobody reaches
// would be a line that never fills in.
//
// Every path here redirects to the page, so a reload enters nothing twice.
class mod_host_add implements Module {
	/** PAGE is the inventory, where the form posted from and where a reader lands. */
	static function PAGE() {
		return "/inventory";
	}

	/** WANTED is the question for a post with no address on it. */
	static function WANTED() {
		return "A host goes in by the address ssh signs in to: a name or an IP.";
	}

	/** HELD is what an address the inventory already holds is told. */
	static function HELD() {
		return "The inventory holds that address already.";
	}

	/** CLOSED is what an address no login reaches is told. */
	static function CLOSED() {
		return "No ssh login of the instance signs in to that address. task-ui tried debian and root with every key under Settings, Keys; check that the host accepts one of those users.";
	}

	function name() {
		return "inventory";
	}

	function title() {
		return "Inventory";
	}

	function icon() {
		return "server";
	}

	function serve() {
		$db = Task\DB::writer();
		$chrome = new Task\Chrome($db);

		if (!$chrome->allowed("inventory/edit")) {
			$view = new Task\View($this, $chrome);
			$view->refused();

			return;
		}

		$view = new Task\View($this, $chrome);

		if ($chrome->requireWorkspace($view) === null) {
			return;
		}

		$address = trim(Task\Route::input("address"));
		$user = trim(Task\Route::input("user"));
		$name = trim(Task\Route::input("name"));

		if ($address === "") {
			Task\Route::fail(self::PAGE(), self::WANTED());

			return;
		}

		// A destination may be host or user@host; a separate user hints the login to try first.
		$host = $address;

		if (strpos($address, "@") !== false) {
			list($inline, $host) = explode("@", $address, 2);

			if ($user === "") {
				$user = trim($inline);
			}
		}

		$store = new Task\Inventory\Hosts($db);

		if (is_array($store->find($host))) {
			Task\Route::fail(self::PAGE(), self::HELD());

			return;
		}

		$login = $user === "" ? Task\Host::reach($host) : Task\Host::reachAs($host, $user);

		if ($login === "") {
			Task\Route::fail(self::PAGE(), self::CLOSED());

			return;
		}

		$store->add($name, $host, Task\Inventory\Hosts::MANUAL(), $login, $chrome->name());
		Task\Route::notice(self::PAGE(), "Host added");
	}
}

if (PHP_SAPI === "http") {
	$mod = new mod_host_add;
	$mod->serve();
}
