# The workspace boundary

task-ui used to run everything in one root with an `internal` workspace as the default. A run, a thread, a schedule, an artifact and a workflow row stored a folder but no workspace, and every page read shared storage. A reader of one workspace could see another's rows, and every root project sat at the instance.

A workspace is now the data boundary. Rows hold `workspace_id`; the PHP stores scope every query and the Go stores take the workspace in the constructor. A page under `/w/{workspace}` reads that workspace alone and answers 404 for a row of another. The instance pages, `/`, `/inventory`, `/runs`, `/users` and `/settings`, read across workspaces and are the only ones that do. The internal workspace and its history are deleted; root jobs run with no workspace and the server's `HOME`.

The filesystem follows the same line. A workspace is a directory with `agent-data/`, the context and HOME of its runs, and `repo/`, one directory per project checkout under its own name. A project has its context in `agent-data/<name>/` and its checkout in `repo/<name>/`. Source is a means; the durable surface is the context: `AGENTS.md`, the prompts, the memory, the ask index and the wiki. Each context is a git repository, tracked bare as `w<workspace id>.git` and `p<project id>.git` under the data directory, so a workspace's learnings move with its repository.

The consequence is that the workspace owns what a run reads and writes. The runner composes the prompt from the workspace and nearest project context, exports the user's git identity and enables the `gopls` MCP server for a Go checkout. Memory and the ask index live under the context and answer with a backlink to the file and line they came from. The security rule is the same as before: workspaces organise trusted people, and the OS user, the key folder, the database and every checkout stay shared.

## The root is not a workspace

There is no workspace named `internal`: no row, no page, no link. `internal` is the ID of the instance scope, the root itself and a run with no folder. A row came back once, to task.localhost, because an older binary shared `data/` with the current one and seeded it at boot.

Four things hold the line. `storage.WorkspaceStorage.Create` refuses the folder. `app.prepare` runs `PurgeInternal`, deleting a row and its schedules at every start. `rules/internal.yml` refuses a `model.Workspace` literal or a statement that names `model.Default` as its folder. `app/app_integration_test.go` boots an instance over a database holding the row and asserts it is gone, and asserts `/f/internal` and `/w/internal` answer 404.

A row under `internal` is a regression, not a state to migrate.
