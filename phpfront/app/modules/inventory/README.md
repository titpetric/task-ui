# Inventory

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_inventory is the hosts page: what Beszel monitors largest first, the pools the hosts sum into, and with the hosts permission the form that runs one command on many of them at once.

Every fact of a host is the host's and not a row of this instance, so they come over the binding in one call: Task\Host::inventory() reads the hub, the ssh logins and what each host last told, sums the pools and hands back one answer. The page draws it and computes no fact a host decides.

The reader's hosts permission goes into that call, because it is what makes task-ui read a host now rather than answer out of what the host last told.

## Pages

| Method | Path                                         | Answered by                              |
|--------|----------------------------------------------|------------------------------------------|
| `GET`  | `/w/{workspace}/inventory/hosts/{name}`      | [`mod_host.php`](mod_host.php)           |
| `GET`  | `/inventory/hosts/{name}`                    | [`mod_host.php`](mod_host.php)           |
| `POST` | `/w/{workspace}/inventory/hosts`             | [`mod_host_add.php`](mod_host_add.php)   |
| `POST` | `/inventory/hosts`                           | [`mod_host_add.php`](mod_host_add.php)   |
| `POST` | `/w/{workspace}/inventory/hosts/{id}/delete` | [`mod_host_drop.php`](mod_host_drop.php) |
| `POST` | `/inventory/hosts/{id}/delete`               | [`mod_host_drop.php`](mod_host_drop.php) |
| `GET`  | `/w/{workspace}/inventory/hosts/new`         | [`mod_host_new.php`](mod_host_new.php)   |
| `GET`  | `/inventory/hosts/new`                       | [`mod_host_new.php`](mod_host_new.php)   |
| `GET`  | `/w/{workspace}/inventory`                   | [`mod_inventory.php`](mod_inventory.php) |
| `GET`  | `/inventory`                                 | [`mod_inventory.php`](mod_inventory.php) |

## Operations

### `Hosts`

Hosts reads and writes the host table: the machines of the inventory, the ones a person entered and the ones the Beszel hub reported. The table is this module's and no other page reads it, so every statement over it lives here. The address is the key: a machine goes in once, under the address ssh signs in to. Nothing here removes a row on its own. A host the hub stops reporting, one that is down and one somebody rebuilt all stay until a person removes them.

| Method                                       | What it does                                                                                                                           |
|----------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------|
| `all()`                                      | all is every host, by name.                                                                                                            |
| `find($address)`                             | find is the host of an address, or false where no row holds it.                                                                        |
| `add($name, $address, $source, $login, $by)` | add writes a host and returns its ID, or "" for an address the inventory holds. The name is the address where none is given.           |
| `drop($id)`                                  | drop takes a host out by ID.                                                                                                           |
| `seen($name, $address)`                      | seen writes a host the hub reports under an address no row holds, and returns its ID or "". A row already there keeps the name it has. |

---

The operations are the classes of `storage/` and `code/`, which hold every statement and every rule this module runs.
