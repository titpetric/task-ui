# 

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_wiki is a workspace's agent-written wiki under agent-data/wiki: the pages, newest first, and one page rendered as markdown.

The pages are read only here. They are files of the workspace's context repository, written by the agents that work in it and edited through the file editor, which commits the change as the reader.

## Pages

| Method | Path                            | Answered by                    |
|--------|---------------------------------|--------------------------------|
| `GET`  | `/w/{workspace}/wiki`           | [`mod_wiki.php`](mod_wiki.php) |
| `GET`  | `/w/{workspace}/wiki/{rest...}` | [`mod_wiki.php`](mod_wiki.php) |

## The data model

No page of this module reads a table of its own. The chrome every page draws reads the instance's, which `docs/phpfront.md` lists once.

## Operations

This module owns no data model of its own. It reads the instance's tables through `code/Task`.

---

The tables come from `tables()` on `mod_wiki`. The operations are the classes of `storage/`, which hold every statement this module runs.
