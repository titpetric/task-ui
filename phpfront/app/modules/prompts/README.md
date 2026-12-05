# Prompts

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_prompts is the prompt files a run of a workspace reads: the context the workspace starts with, the tools it adds and the map of the rest.

The instance page describes the defaults every workspace starts from; the workspace page lists its own files and opens them in the file editor. Every file but a managed AGENTS.md writes back to the workspace's context repository, committed as the reader.

## Pages

| Method | Path                              | Answered by                          |
|--------|-----------------------------------|--------------------------------------|
| `GET`  | `/settings/prompts`               | [`mod_prompts.php`](mod_prompts.php) |
| `GET`  | `/w/{workspace}/settings/prompts` | [`mod_prompts.php`](mod_prompts.php) |

## The data model

No page of this module reads a table of its own. The chrome every page draws reads the instance's, which `docs/phpfront.md` lists once.

## Operations

This module owns no data model of its own. It reads the instance's tables through `code/Task`.

---

The tables come from `tables()` on `mod_prompts`. The operations are the classes of `storage/`, which hold every statement this module runs.
