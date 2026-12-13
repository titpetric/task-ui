# Ask

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_ask is a workspace's ask index as a page: a question, the sources that answer it rendered as markdown, and the draft that sends them to Claude.

The index reads the workspace's context and its projects' checkouts. A question may name what it is about, the way `workspace:name project:name limit:5` writes it, and the answer names the workspace and project of every source so a reader knows where it came from.

## Pages

| Method | Path                       | Answered by                              |
|--------|----------------------------|------------------------------------------|
| `GET`  | `/w/{workspace}/ask`       | [`mod_ask.php`](mod_ask.php)             |
| `POST` | `/w/{workspace}/ask/index` | [`mod_ask_index.php`](mod_ask_index.php) |

## Operations

This module owns no classes of its own. It reads the instance's tables through `code/Task`.

---

The operations are the classes of `storage/` and `code/`, which hold every statement and every rule this module runs.
