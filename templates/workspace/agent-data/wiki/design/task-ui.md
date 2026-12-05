# task-ui: a task-dispatch harness

task-ui is not a repository browser. Its unit is the act: an owner, a workspace,
a project, the context the act reads, its execution, what it leaves, and the
check that says it is done. A checkout is a means to an act, not the endpoint.

A workspace is the boundary for data: reads, writes, execution, secrets,
artifacts and git. A session works on exactly one `[workspace, project]` pair.
The pair decides which context is loaded and where a learning is kept.

Context is a product. The nearest `AGENTS.md` wins; prompts, memory and the
index exist so a session does not rediscover the tree. The index maps the
source, the memory keeps decisions, and the logs keep output out of the prompt.

Long work is a relay. An initializer writes `memory/progress.md` and the
acceptance checks. Later sessions read the progress, do one increment, verify
externally and rewrite the progress. A subagent gets a clean task and returns a
distilled answer.

Sources:

- [agents.md](https://agents.md/) for nested AGENTS.md and nearest-file precedence.
- [Effective context engineering for AI agents](https://www.anthropic.com/research/effective-context-engineering-for-ai-agents) for compaction and a finite context budget.
- [Effective harnesses for long-running agents](https://www.anthropic.com/research/effective-harnesses-for-long-running-agents) for the initializer/coding split and the progress file.
- [Managing LLM context windows](https://arize.com/blog/how-to-manage-llm-context-windows-for-ai-agents/) for clean-context subagents that return an answer.
- [Agentic verification](https://addyo.substack.com/p/agentic-verification) for external, testable completion criteria.

## Changelog

| Date | Change | Commit |
|---|---|---|
| seeded | the first design page | |
