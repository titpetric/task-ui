<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Actions

Three words, kept apart:

- A **tool** is a capability: `git`, `splint`, `curl`, a search binary. It has a
  command line and an exit code.
- A **skill** is a procedure written for a model: when to reach for a tool and in
  what order. Skills are prose and live beside the work.
- An **action** is a dispatchable act: a named intent task-ui schedules, runs and
  records. Every action uses tools, and may use skills. An action is what task-ui
  can start without a conversation.

An action file states, in this order:

```text
intent        one sentence, the outcome
inputs        names, types, where each comes from
context       files and AGENTS.md to read, in order
tools         the commands it may run
steps         the deterministic sequence
acceptance    a command and its expected exit code or output
artifacts     what it leaves in artifacts/ and where
```

Acceptance is external. "Done" is a command that exits 0, not a model's report.
An action that cannot state one is a draft; keep it out of a schedule.

task-ui schedules actions; this directory holds their definitions. A project
`AGENTS.md` may override an action's context, never its acceptance.
