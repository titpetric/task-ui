# Prompts

A prompt is the context a run starts with. task-ui keeps it in the workspace's `agent-data/` as files: `AGENTS.md`, `prompts/context.md` and `prompts/TOOLS.md`. The nearest project's `agent-data/` adds its own. The runner reads them, in that order, and appends them to the system prompt of every Claude run.

## The files

| File | Who writes it | What it says |
|---|---|---|
| `AGENTS.md` | task-ui | The layout, the read order, the rules and the command map. Read only in the page |
| `prompts/context.md` | you | What this workspace is for, its shared conventions, what a new session must know |
| `prompts/TOOLS.md` | you | The tools the workspace uses: command, purpose, invocation, contract and location |
| `prompts/AGENTS.md` | task-ui | The filename order and limits of prompt files |
| `wiki/README.md` | an agent | The index of the wiki, newest page first |
| `memory/progress.md` | an agent | The last session's state and the next step |
| `index/tree.md` | a tool | The generated map of the projects and jobs |

A managed file opens with the line that task-ui renders it. Editing one is refused or lost on the next render; edit `context.md`, `TOOLS.md` and the wiki around it.

## How a run reads them

The runner composes `TASK_UI_SYSTEM_CONTEXT` from the workspace's `AGENTS.md`, `prompts/context.md` and `prompts/TOOLS.md`, then the nearest project's `AGENTS.md` and `prompts/`. Claude Code reads the checkout's own `AGENTS.md`, in its directory and the directories above it, so the nearest file to the work wins without the runner naming it.

The user's own text follows, from **System prompt** on their settings page, `PUT /api/me/settings` with `{"system_template": "..."}`. It is the last word, appended after the workspace's files. The same settings page sets **Git author name** and **Git author email**, which the runner exports as `GIT_AUTHOR_*` and `GIT_COMMITTER_*` for every commit the run makes.

## The pages

- `/settings/prompts`, the instance page, lists the defaults every workspace starts from and opens them read only.
- `/w/<workspace>/settings/prompts` lists the workspace's files and opens the editable ones in the file editor. A save writes the file into the context repository and commits it as the reader.
- `/w/<workspace>/wiki` lists the wiki, newest page first, and renders one page. The pages are written by agents; a user reads them and edits them through the file editor at `/w/<workspace>/settings/prompts`, which commits the change.

Reading takes `prompt/view`; a write takes `prompt/edit`.

## What a prompt says

A prompt file states a standing fact: what the workspace is for, the command that builds it, the trap in the deploy. It does not restate the code. A procedure that took a session to work out belongs in `memory.db` as a point and in `TOOLS.md` when it repeats; a fact that changes with the next commit belongs in the wiki's changelog or nowhere.

```
prompts/context.md

The workspace ships static sites. Every project has a compose.yml;
the image is built by the shared Dockerfile in tree/site-builder.

A deploy runs from deploy/scripts, never from a project.
```

---

Previous: [Agent data](agent-data.md) · Next: [Workspaces](workspaces.md) · [Contents](../README.md)
