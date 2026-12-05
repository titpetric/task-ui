<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Actions

A tool is a capability, a skill is a procedure, an action is a dispatchable act.
This project's actions are the ones that only make sense for this checkout:
build, test, release, and the checks that say done.

State intent, inputs, context, tools, steps, acceptance and artifacts. Acceptance
is a command with an expected exit code. An action that cannot state one is not
scheduled.

An action shared by every project of the workspace belongs in the workspace, at
`../../../agent-data/actions/`.
