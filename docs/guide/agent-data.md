# Agent data

Every workspace and every project keeps a context directory, `agent-data/`, beside its source. It is the `HOME` of the workspace's runs, the first thing an agent reads, and a git repository of its own.

```
<root>/malta/agent-data/                    the workspace's context, HOME of its runs
<root>/malta/tree/task-ui/tree/             the checkout of the project malta/task-ui
<root>/malta/tree/task-ui/agent-data/       the project's context
```

The workspace's `agent-data/` holds what every project shares. A project's `agent-data/` holds what is true of one checkout. The workspace's file wins over the instance's template, and the nearest `AGENTS.md` to the work wins over both. [Agents.md](https://agents.md/) states the rule for nested files.

## What is in it

| Path | What it holds |
|---|---|
| `AGENTS.md` | The root description: layout, read order, command map, links. Managed by task-ui, do not edit |
| `index/tree.md` | The generated source map of the projects, jobs and entry files |
| `index/ask.db` | The searchable index of docs, doc comments and symbols |
| `memory/progress.md` | The handoff between sessions: what is true now and the next step |
| `memory/memory.db` | Durable points: questions, answers, evidence and links |
| `prompts/context.md` | Extra context for the user's chats in this workspace |
| `prompts/TOOLS.md` | How to create, name, test and retire a tool under `tools/` |
| `state/spec.md` | The user's active instructions, verbatim |
| `logs/` | Command output, one file per run and step |
| `wiki/` | The agent-written knowledge base, rendered at `/w/<workspace>/wiki` |
| `actions/`, `optim/`, `tools/`, `scratchpad/`, `artifacts/` | Dispatchable acts, context budget, executable helpers, transient work, artifact types |

The directories are created with the templates in `templates/workspace/agent-data/` and `templates/project/agent-data/`. An `AGENTS.md` is rendered again on the workspace's or project's next start, and every other file is written only when it is missing.

## The repository

`agent-data/` is a git repository. task-ui initializes it on `main` and commits the templates as `task-ui <task-ui@localhost>`. A run commits its changes as its user: the runner exports `GIT_AUTHOR_NAME`, `GIT_AUTHOR_EMAIL`, `GIT_COMMITTER_NAME` and `GIT_COMMITTER_EMAIL` from the user's settings.

Two bare repositories track the contexts: `<data>/internal/git/w<workspace id>.git` for the workspace and `p<project id>.git` for a project. They are added as the remote `internal`. Source checkouts keep their own `origin`.

## HOME

Every run in a workspace gets the workspace's `agent-data/` as `HOME` and `TASK_UI_HOME`. The instance's own `HOME` stays in use for the variables in [Workspaces](workspaces.md#the-context): registry logins, Claude Code's settings, the caches and `GOPATH`.

## The prompt

The runner composes a run's context from the files, in this order:

1. The workspace's `AGENTS.md`, `prompts/context.md` and `prompts/TOOLS.md`.
2. The nearest project's `AGENTS.md` and `prompts/`.
3. The user's system prompt from their settings.

Claude Code reads the `AGENTS.md` of the directory it works in and the directories above it. The composed text goes in through `--append-system-prompt`, in the variable `TASK_UI_SYSTEM_CONTEXT`, with the user's own text in `TASK_UI_SYSTEM_TEMPLATE`. Edit the files at `/w/<workspace>/settings/prompts`; the instance defaults, which a new workspace starts from, are at `/settings/prompts`. [Prompts](prompts.md) has the format.

## Memory

`memory/memory.db` is a SQLite database of points. A point is a question, its answer, its evidence and a kind: `faq`, `fact`, `procedure` or `decision`. Points link to each other, and a superseded point keeps its row but answers no question.

```sh
task-ui memory add --scope workspace --kind procedure "How do I cut a release?" "Run atkins release on main."
task-ui memory ask "cut a release"
task-ui memory show <id>
task-ui memory related <id>
task-ui memory link <from> supersedes <to>
```

A fact true of one checkout belongs to the project; a procedure that worked in a second project is promoted to the workspace and linked. The workspace's database holds both scopes, named in `scope`, `workspace` and `project`.

## The ask index

`index/ask.db` is built for each workspace by `task-ui ask index` and by the page's build button. It reads every markdown file in the workspace's `agent-data/`, every project's checkout and every project's `agent-data/`, plus Go doc comments and declarations and PHP docblocks and declarations. Every chunk keeps the path, the line, the ingest time and a hashed term vector.

The Ask page retrieves the matching documents, sends each source's full text to Claude as numbered context, and renders Claude's markdown answer with `[n]` citations linked to the document source. A result lists the source documents that support the answer, one card per document, not isolated snippets; an answer combining topics cites each document it used. When nothing supports the question, the page says so and names the gap: write or extend the doc that answers it.

```sh
task-ui ask index            # from the directory holding the project's tree/ and agent-data/
task-ui ask "where are artifacts stored"
```

The database is chosen the same way for both commands: the project's `agent-data/index/ask.db` when the working directory is inside its checkout, else the workspace's. `-db` names another. The page at `/w/<workspace>/ask` asks the workspace's index and renders the generated answer with links to its full source documents. A Go checkout enables the `gopls` MCP server for the run when it holds `go.mod` and the PATH has `gopls`, so structural questions are answered at the definition and reference.

## State and logs

Long work is a relay. Before a step, write the session to `state/session/<session>.json`: objective, plan, current step, files touched and questions left. After the step, write it again. A restarted session reads that record and the last log.

Every command runs through `task-ui step -- <command>`, which writes its output to `logs/<run>/<step>.log` and its command, exit code, log path and stamps to `state/session/<run>.json`. An exit code of 0 prints the command, the code and the log path; a non-zero code adds the last 40 lines of the log. The run is `$TASK_UI_RUN_ID`, else `session`; `-run` and `-name` override both. The context is the nearest project's when the working directory is inside its checkout, else the workspace's; `-home` names another. Observations already acted on are not knowledge. Only outcomes, decisions and specs are.

## Wiki

`wiki/` is the agent-written knowledge base: one page per subject, with a source for every claim and a changelog at the bottom. An agent writes and updates the pages; a user reads them at `/w/<workspace>/wiki`. The pages are files of the context repository, so the history of the page is the history of the commit.

## Isolation

A workspace is the data boundary: reads, writes, execution, secrets, artifacts and git. The context is inside the boundary: whoever can commit to a workspace's `agent-data/` shapes every run in it, through its `AGENTS.md`, its skills, its `memory.db` and its prompts. Runner rights and the right to push a workspace's repositories belong with people you would trust with every workspace on the instance. Destructive acts (delete, force-push, production deploy, host power operations) require the acting user's confirmation; everything else runs.

---

Previous: [Workspaces](workspaces.md) · Next: [Prompts](prompts.md) · [Contents](../README.md)
