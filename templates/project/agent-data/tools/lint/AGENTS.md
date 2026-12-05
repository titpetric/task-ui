<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Lint

`task-ui lint` checks this project's structural facts: the checkout is clean on
`main`, the generated index matches the tree, every action names an acceptance
command, and no AGENTS.md was edited by hand.

It prints one finding per line and exits 0 when there are none, 1 when there
are, 2 when it could not run. It writes nothing.
