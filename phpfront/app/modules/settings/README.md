# Settings

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_settings is the index of the settings: the steps in the order an instance is set up in, each with how much it holds.

The page reads and does not write. It is the one step that is not a step itself, so it draws no trail at the foot: a reader is at the start of the walk and every row is a way into it.

## Pages

| Method | Path                                         | Answered by                                                  |
|--------|----------------------------------------------|--------------------------------------------------------------|
| `GET`  | `/settings/harnesses/{id}`                   | [`mod_harness_edit.php`](mod_harness_edit.php)               |
| `GET`  | `/settings/harnesses/new`                    | [`mod_harness_new.php`](mod_harness_new.php)                 |
| `GET`  | `/settings/harnesses`                        | [`mod_harnesses.php`](mod_harnesses.php)                     |
| `GET`  | `/settings/instance`                         | [`mod_instance.php`](mod_instance.php)                       |
| `GET`  | `/settings/integrations`                     | [`mod_integrations.php`](mod_integrations.php)               |
| `GET`  | `/settings/keys/{name}`                      | [`mod_key_edit.php`](mod_key_edit.php)                       |
| `GET`  | `/settings/keys/generate`                    | [`mod_key_generate.php`](mod_key_generate.php)               |
| `GET`  | `/settings/keys/upload`                      | [`mod_key_upload.php`](mod_key_upload.php)                   |
| `GET`  | `/settings/keys`                             | [`mod_keys.php`](mod_keys.php)                               |
| `GET`  | `/settings/models/combos/{id}`               | [`mod_model_combo_edit.php`](mod_model_combo_edit.php)       |
| `GET`  | `/settings/models/combos/new`                | [`mod_model_combo_new.php`](mod_model_combo_new.php)         |
| `GET`  | `/settings/models/resources/{id}`            | [`mod_model_resource_edit.php`](mod_model_resource_edit.php) |
| `GET`  | `/settings/models/resources/new`             | [`mod_model_resource_new.php`](mod_model_resource_new.php)   |
| `GET`  | `/settings/models`                           | [`mod_models.php`](mod_models.php)                           |
| `GET`  | `/settings/permissions`                      | [`mod_permissions.php`](mod_permissions.php)                 |
| `GET`  | `/w/{workspace}/settings/projects/{rest...}` | [`mod_project_edit.php`](mod_project_edit.php)               |
| `GET`  | `/settings/workspaces/projects/{rest...}`    | [`mod_project_edit.php`](mod_project_edit.php)               |
| `GET`  | `/w/{workspace}/settings/projects/new`       | [`mod_project_new.php`](mod_project_new.php)                 |
| `GET`  | `/settings/workspaces/projects/new`          | [`mod_project_new.php`](mod_project_new.php)                 |
| `GET`  | `/settings/retention`                        | [`mod_retention.php`](mod_retention.php)                     |
| `GET`  | `/settings/secrets/edit`                     | [`mod_secret_edit.php`](mod_secret_edit.php)                 |
| `GET`  | `/settings/secrets/new`                      | [`mod_secret_new.php`](mod_secret_new.php)                   |
| `GET`  | `/settings/secrets/{id}/reads`               | [`mod_secret_reads.php`](mod_secret_reads.php)               |
| `GET`  | `/settings/secrets`                          | [`mod_secrets.php`](mod_secrets.php)                         |
| `GET`  | `/w/{workspace}/settings/secrets`            | [`mod_secrets.php`](mod_secrets.php)                         |
| `GET`  | `/settings`                                  | [`mod_settings.php`](mod_settings.php)                       |
| `GET`  | `/settings/telemetry`                        | [`mod_telemetry.php`](mod_telemetry.php)                     |
| `GET`  | `/settings/users/{id}`                       | [`mod_user_by_id.php`](mod_user_by_id.php)                   |
| `GET`  | `/settings/users/new`                        | [`mod_user_new.php`](mod_user_new.php)                       |
| `GET`  | `/settings/users`                            | [`mod_users.php`](mod_users.php)                             |
| `GET`  | `/settings/workspaces/new`                   | [`mod_workspace_new.php`](mod_workspace_new.php)             |
| `GET`  | `/w/{workspace}/settings`                    | [`mod_workspace_settings.php`](mod_workspace_settings.php)   |
| `GET`  | `/settings/workspaces`                       | [`mod_workspaces.php`](mod_workspaces.php)                   |

## Operations

### `Harnesses`

Harnesses reads the harness_def table: the CLI definitions an agent profile runs.

| Method     | What it does                                      |
|------------|---------------------------------------------------|
| `all()`    | all is every harness definition in display order. |
| `row($id)` | row is one harness definition by ID, or null.     |
| `names()`  | names are the definition names keyed by ID.       |

### `Keys`

Keys reads the key tables: the instance SSH keys, and the two tables that say who gets one, by the role a user acts with and by their name. The Keys page is this module's and the statements are here with it. The tables are the Go keystore's to write and migrate, under keystore/schema/, which is why this module's own schema/ creates none of them. No private material is here: the keystore holds it and it does not enter PHP.

| Method              | What it does                                                                       |
|---------------------|------------------------------------------------------------------------------------|
| `ssh()`             | ssh is the name of every instance SSH key, by name; a workspace's own is no run's. |
| `roles()`           | roles is the roles each key is granted to, by key name.                            |
| `holders()`         | holders is the users each key is granted to, by key name.                          |
| `links($statement)` | links reads one of the two grant tables as the values of each key name.            |

### `Models`

Models reads the model_resource and harness_model tables, and the model resource keys kept in secret rows.

| Method          | What it does                                                                                                                              |
|-----------------|-------------------------------------------------------------------------------------------------------------------------------------------|
| `resources()`   | resources is every model resource by name.                                                                                                |
| `combos()`      | combos is every harness and model resource pair by name.                                                                                  |
| `resource($id)` | resource is one model resource by ID, or null.                                                                                            |
| `combo($id)`    | combo is one combo by ID, or null.                                                                                                        |
| `keyed()`       | keyed is the ID of every model resource with a stored API key, by ID. integration/store.go stores the key in scope model:<id> as api_key. |

### `Policies`

Policies reads and writes the permission_policy table: an effect per path, per subject. A subject is a role or a user, by name; the admin role holds no entries. The table is this module's, which draws the permissions page. What an entry means to a reader is Task\Policy.

| Method                                 | What it does                                                                                          |
|----------------------------------------|-------------------------------------------------------------------------------------------------------|
| `policy($kind, $subject)`              | policy is a subject's entries.                                                                        |
| `put($kind, $subject, $path, $effect)` | put sets a subject's entry for a path, or removes it with an empty effect so the path inherits again. |
| `forget($kind, $subject)`              | forget removes every entry of a subject, as when its user goes.                                       |

### `Projects`

Projects reads the project table: which projects the sidebar hides, the folder of every project row, and one row by folder. The table is this module's, which draws the Projects page. What a project means to a page - its workspace, its crumbs, what a move of it leaves behind - is Task\Project.

| Method         | What it does                                                                                                                                                                                                                                                |
|----------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `hidden()`     | hidden is the folder of every project set not to show in the sidebar.                                                                                                                                                                                       |
| `folders()`    | folders is the folder of every project row, which the workspaces count beside the directories the host walked. A row whose directory is not there yet is a project of its workspace all the same: the clone failed and the page lists it with git's output. |
| `row($folder)` | row is the project a folder names, null where no row does. A directory somebody made by hand has no row, and the page of it draws the settings of a project the instance keeps nothing about.                                                               |

### `Refs`

Refs reads the rows of this module's tables that name a folder: a variable and an env file, which a move of the project leaves where they were. Each owning module answers for its own tables, and Task\Project asks all of them. An ID may hold the underscore LIKE matches any character with, so the match is on the ID itself or on the ID and a slash as a prefix. storage/folder_ref_storage.go.

| Method    | What it does                                                          |
|-----------|-----------------------------------------------------------------------|
| `of($id)` | of is the variables and the env files a folder and its children name. |

### `Secrets`

Secrets reads the secret and secret_read tables: the environment variables and secrets a workspace's runs are given, and which run got which. The tables are this module's, which draws the Secrets page. No value is here: a secret's value is encrypted with the instance's key and the key does not enter PHP, so nothing answers more than what a page counts or lists. What a row means to a page is Task\Secret.

| Method                                | What it does                                                                                                                                                                                                                                                                                                                                                                                                  |
|---------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `count()`                             | count is how many variables the settings list, the internal scopes apart.                                                                                                                                                                                                                                                                                                                                     |
| `scopes()`                            | scopes is the scope of every variable the settings list, one entry per variable, which the keys page counts by workspace.                                                                                                                                                                                                                                                                                     |
| `all()`                               | all is every variable the settings list, in the order the page draws them: those of every workspace first, then each workspace's, then a folder's, and by name inside each. storage/secret_storage.go:81.                                                                                                                                                                                                     |
| `counts()`                            | counts is how many runs got each variable, by its ID.                                                                                                                                                                                                                                                                                                                                                         |
| `last()`                              | last is the newest read of each variable, by its ID. The newest is the greatest rowid and not the greatest timestamp, for the reason reads() gives: the reads of one run share a millisecond.                                                                                                                                                                                                                 |
| `byId($id)`                           | byId is one variable the settings list, or null. An internal scope's setting is no variable of the settings, so an ID that names one answers as an ID that names nothing.                                                                                                                                                                                                                                     |
| `edited($id, $scope, $name)`          | edited is the variable a form was opened on: the row an ID names, or the row a scope and a name name where no ID was given, null where neither names one. frontend/secret.go:127. The integration scope is not left out here, which byId() leaves out: the form opens whatever row it was pointed at, and a service's own setting has a form like any other variable.                                         |
| `reads($id, $before, $after, $limit)` | reads is a page of the runs that got a variable, newest first, or oldest first for a page read after a cursor, which is reversed here. The order is the row's and not the timestamp's: the reads of one run are written in one transaction and share a millisecond, so a timestamp orders none of them and rowid orders all of them. The cursor is a read's ID, and a cursor whose row is gone keeps nothing. |

### `Settings`

Settings reads the setting table: the instance's own values, by name. The table is this module's. What a value means - the retention rules, the sidebar's limits - is read off it by the class that owns that question.

| Method     | What it does                                                                                                                                                  |
|------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `values()` | values is the table by name. The whole table is read in one statement, as the cleanup reads it: the rows are a handful and the names of two of them per kind. |

### `Sidebars`

Sidebars reads and writes the sidebar table and each user's own order of it: the top block of the sidebar, and the rows the Sidebar settings page edits. The tables are this module's. What a row draws and who sees it is Task\Sidebar.

| Method                                | What it does                                                                                                                                                                           |
|---------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `all()`                               | all is every row, hidden ones included, in the order the table holds.                                                                                                                  |
| `mine($userID)`                       | mine is the sidebar as one user sees it: the instance's rows, with the user's own position and hidden flag over each link the user saved. An empty user is the instance's order alone. |
| `byHref($href)`                       | byHref is one row by its link, or null.                                                                                                                                                |
| `ensure($rows)`                       | ensure writes a row for each link the table does not hold.                                                                                                                             |
| `order($hrefs, $hidden)`              | order writes the position and the hidden flag of each link, in one transaction.                                                                                                        |
| `orderUser($userID, $hrefs, $hidden)` | orderUser writes one reader's order and hidden flags, in one transaction. A link the instance's table does not hold is skipped.                                                        |

### `Tools`

Tools reads the tool table: what the last check recorded of the runtimes and the tools the image carries. The table is this module's, which draws the Instance page. What a row means and which category it belongs to is Task\Toolset.

| Method  | What it does                                                             |
|---------|--------------------------------------------------------------------------|
| `all()` | all is every tool the last check recorded, by category and then by name. |

### `UserSettings`

UserSettings reads and writes one user's own values, a value by name: the workspace the pages open on, the agent a prompt starts as and the voice a dictation uses.

| Method                                | What it does                                                       |
|---------------------------------------|--------------------------------------------------------------------|
| `values($userID)`                     | values is every value the user set, keyed by name.                 |
| `get($userID, $name, $fallback = "")` | get is one value of the user's, $fallback where the user set none. |
| `set($userID, $name, $value)`         | set writes one value of the user's.                                |
| `remember($userID, $workspace)`       | remember writes the workspace the user's pages open on.            |

### `Workspaces`

Workspaces reads the workspace table: the folder of every workspace, the rows themselves, each title, and the sidebar limit of the ones that set one. The table is this module's, which draws the Workspaces page. What a workspace means to a page - where its home is, which projects are inside it - is Task\Workspace.

| Method         | What it does                                                                                                                             |
|----------------|------------------------------------------------------------------------------------------------------------------------------------------|
| `folders()`    | folders is the folder of every workspace, in the sidebar's order.                                                                        |
| `names()`      | names is the folder of every workspace, in the sidebar's order.                                                                          |
| `all()`        | all is every workspace row, in the sidebar's order.                                                                                      |
| `row($folder)` | row is one workspace row by folder, or null.                                                                                             |
| `titles()`     | titles is the title of every workspace, by folder.                                                                                       |
| `limits()`     | limits is how many projects the sidebar lists for a workspace that limits them, by folder; a workspace that lists every one is not here. |

---

The operations are the classes of `storage/` and `code/`, which hold every statement and every rule this module runs.
