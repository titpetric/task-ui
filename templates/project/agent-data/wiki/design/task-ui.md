# Project context

This project keeps its source in `../../tree/` and its context here. The
checkout is a git repository of its own; this directory is another, pushed to a
bare repository under the task-ui data directory.

The workspace holds what every project shares: the prompts, the actions that
apply to all of them, and the memory of procedures that worked twice. This
project holds what only it needs. A session works on one project at a time and
takes its rules from the nearest AGENTS.md.

Sources:

- [agents.md](https://agents.md/) for nested instructions and precedence.

## Changelog

| Date | Change | Commit |
|---|---|---|
| seeded | the first context page | |
