# Sign in

Generated from the module by `atkins docs`. DO NOT EDIT.

## Pages

| Method | Path                     | Answered by                                      |
|--------|--------------------------|--------------------------------------------------|
| `GET`  | `/login`                 | [`mod_login.php`](mod_login.php)                 |
| `GET`  | `/users/{name}`          | [`mod_profile.php`](mod_profile.php)             |
| `GET`  | `/setup`                 | [`mod_setup.php`](mod_setup.php)                 |
| `GET`  | `/users/{name}/edit`     | [`mod_user_edit.php`](mod_user_edit.php)         |
| `GET`  | `/users/{name}/settings` | [`mod_user_settings.php`](mod_user_settings.php) |

## Operations

### `Agents`

Agents reads the user_agent_profile table: one agent user's harness, endpoint and system prompt, and the user marked the default agent.

| Method          | What it does                                                     |
|-----------------|------------------------------------------------------------------|
| `get($userID)`  | get is a user's profile, or null.                                |
| `defaultUser()` | defaultUser is the user marked the default agent, or null.       |
| `defaultName()` | defaultName is the default agent's name, "" when none is marked. |

### `Users`

Users reads the user table: one user by ID or by name, every user by name, how many there are, how many are admins, and the agents a reply may be written as. The table is this module's, which draws the sign in page, a user's own page and the form that edits one. What a user may do - the role, the folders, the permissions - is Task\User.

| Method          | What it does                                   |
|-----------------|------------------------------------------------|
| `get($id)`      | get is one user by ID, or null.                |
| `byName($name)` | byName is one user by name, or null.           |
| `all()`         | all is every user, by name.                    |
| `count()`       | count is how many users there are.             |
| `admins()`      | admins is how many users carry the admin flag. |
| `agents()`      | agents is every user an agent may reply as.    |

---

The operations are the classes of `storage/` and `code/`, which hold every statement and every rule this module runs.
