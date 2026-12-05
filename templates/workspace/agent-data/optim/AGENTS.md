<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Optimisation

The context window is finite. Spend it on the task, not on rediscovery:

- Start from `index/tree.md`, `memory/progress.md` and the active spec.
- Open a file to change it, not to learn it exists.
- A search returns at most five results with a line each. Ask for more only
  when the first page misses.
- Send a subagent a clean task and take back its answer, not its transcript.
- A command that exits 0 contributes its exit code and log path, not its output.
- A command that fails contributes its log path and the last 40 lines.

Compaction: when the context fills, keep the objective, the plan's open steps,
the active spec lines and the last verified fact. Drop observations that
produced no decision.

Measure: a repeated session should read fewer files, not more. If it reads the
same file every time, write a memory point or extend the index instead.
