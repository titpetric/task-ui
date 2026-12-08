# Ask

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_ask is a workspace's ask index as a page: a question, and the chunks of its docs and symbols that answer it, each with the file, line and time.

The index is built by `task-ui ask index` in the checkout; the page reads it through the host, which opens the workspace's index/ask.db.

## Pages

| Method | Path                       | Answered by                              |
|--------|----------------------------|------------------------------------------|
| `GET`  | `/w/{workspace}/ask`       | [`mod_ask.php`](mod_ask.php)             |
| `POST` | `/w/{workspace}/ask/index` | [`mod_ask_index.php`](mod_ask_index.php) |

## The data model

No page of this module reads a table of its own. The chrome every page draws reads the instance's, which `docs/phpfront.md` lists once.

## Operations

This module owns no data model of its own. It reads the instance's tables through `code/Task`.

---

The tables come from `tables()` on `mod_ask`, `mod_ask_index`. The operations are the classes of `storage/`, which hold every statement this module runs.
