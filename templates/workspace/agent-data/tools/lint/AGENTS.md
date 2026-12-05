<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Lint

`task-ui lint` checks the workspace's structural facts: every project has an
`agent-data/` repository, every checkout is clean on `main`, every action names
an acceptance command, and no AGENTS.md was edited by hand.

Contract: it prints one finding per line and exits 0 when there are none, 1
when there are, 2 when it could not run. It writes nothing.
