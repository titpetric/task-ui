<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Project context

This directory is the agent context of one project. The checkout is
`../tree/`; the workspace's context is at `../../../agent-data/`. A file nearer
the work wins, so read this page, then the workspace page, then the code.

Read in this order:

1. `index/tree.md` for the files and symbols worth opening.
2. `memory/progress.md` for the last session's state and next step.
3. The nearest `AGENTS.md` inside `../tree/`, if the project keeps one.
4. The workspace `AGENTS.md` for the rules every project shares.

Rules:

- Work on `main` in `../tree/` and commit there. Push to `origin`.
- Never edit an AGENTS.md file.
- Write to `state/` before a step and after it.
- A learning specific to this checkout stays here; a rule that worked in two
  projects goes to the workspace.
- Ask before a destructive act: a delete, a force-push, a production deploy, a host power operation. Everything else runs.
- Run a command as `task-ui step -- <command>`: its output goes to `logs/`, and only a non-zero exit brings the last lines back.
