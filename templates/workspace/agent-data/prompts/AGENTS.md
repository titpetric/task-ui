<!-- Managed by task-ui. Do not edit any AGENTS.md file. -->

# Prompts

This directory holds extra context for user chats in this workspace. The files
are rendered into the system prompt in this order:

1. `context.md` the workspace's standing context
2. `TOOLS.md` the tools and how to call them
3. the nearest project `AGENTS.md`
4. the project's `prompts/context.md` and `prompts/TOOLS.md`

`context.md` and `TOOLS.md` are user-editable. Keep them short. A fact that
belongs to one project goes in that project. A rule already in an AGENTS.md is
not repeated here.
