# Prompts

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_prompts is the prompt files a run of a workspace reads: the context the workspace starts with, the tools it adds and the map of the rest.

The instance page describes the defaults every workspace starts from; the workspace page lists its own files and opens them in the file editor. Every file but a managed AGENTS.md writes back to the workspace's context repository, committed as the reader.

## Pages

| Method | Path                              | Answered by                          |
|--------|-----------------------------------|--------------------------------------|
| `GET`  | `/settings/prompts`               | [`mod_prompts.php`](mod_prompts.php) |
| `GET`  | `/w/{workspace}/settings/prompts` | [`mod_prompts.php`](mod_prompts.php) |

## Operations

This module owns no classes of its own. It reads the instance's tables through `code/Task`.

---

The operations are the classes of `storage/` and `code/`, which hold every statement and every rule this module runs.
