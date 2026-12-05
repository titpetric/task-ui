<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Workspace context

This directory is the agent context of a task-ui workspace. The workspace owns
every project under `../tree/`. Read in this order:

1. `index/tree.md` for the projects, jobs and entries worth opening.
2. `memory/progress.md` for the last session's state and next step.
3. `state/spec.md` for the user's active instructions, verbatim.
4. The nearest `AGENTS.md` to the files you touch. A file nearer the work wins.

Directories: `actions/` dispatchable acts, `index/` the generated source map,
`logs/` command output, `memory/` durable knowledge, `optim/` context budget,
`prompts/` extra user-chat context, `scratchpad/` transient work, `state/`
resume state, `tools/` executable helpers, `wiki/` the agent-written knowledge
base.

Rules:

- Work in one project at a time, on `main`, and commit there. Push to `origin`.
- Never edit an AGENTS.md file. They are rendered by task-ui and replaced.
- A learning that applies to two or more projects belongs to the workspace.
- Write to `state/` before starting a step and after finishing one.
- Run a command as `task-ui step -- <command>`: its output goes to `logs/`, and only a non-zero exit brings the last lines back.
- Ask before a destructive act: a delete, a force-push, a production deploy, a host power operation. Everything else runs.
- The code says what it does. Do not restate it in a memory or a wiki page.
