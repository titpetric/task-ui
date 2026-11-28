# sidebar-workspaces

Input scope: `data`, the workspace picker, which `Task\Chrome::spaces()`
builds.

| Field    | Type | What it is                              |
|----------|------|-----------------------------------------|
| `spaces` | list | The workspaces, each a row of the list  |

A row carries `id`, `title`, `icon`, `href`, `projectsLabel` and
`foldersLabel`, the same fields the picker's options read.

The dashboard draws these rows alone, as its sidebar: every workspace the
sidebar holds, with its icon, title and counts, each opening the workspace's
page. The menu, the workflow list and the folder tree are left out, because
the dashboard is about the instance and not about a place in it.
