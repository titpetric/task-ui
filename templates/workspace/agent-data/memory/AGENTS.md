<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Memory

`progress.md` is the handoff between sessions: what is true now, what is next,
what failed and why. Read it first; rewrite it last. It is one page, the state
of the work, not a diary.

Durable knowledge worth keeping beyond the current task goes to `memory.db`:

```text
task-ui memory add --scope workspace --kind fact "question" "answer"
task-ui memory ask "what changed about the deploy"
task-ui memory show <id>
task-ui memory related <id>
task-ui memory link <id> supersedes <id>
```

Kinds: `faq`, `fact`, `procedure`, `decision`. A point names its evidence.
When two projects share a procedure, add it to the workspace and link both.
