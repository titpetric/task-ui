# sidebar-workspace-picker

Input scope: `data`, the workspace picker, which `Task\Chrome::spaces()`
builds: the workspaces the sidebar holds a project of, in its order, with the
projects and the folders below them.

| Field      | Type   | What it is                                                |
|------------|--------|-----------------------------------------------------------|
| `spaces`   | list   | The workspaces, each a row of the list                    |
| `here`     | string | The workspace the page is about, "" for none              |
| `current`  | string | The workspace the tree draws first                        |
| `selected` | map    | The current workspace's row                               |
| `multiple` | bool   | Whether there is more than one workspace to switch to     |

A row carries `id`, `title`, `icon`, `href`, `projects`, `folders`,
`projectsLabel` and `foldersLabel`. The picker is a `<details>` with a
`summary` that names the selected workspace and its counts, and a list of the
other workspaces; `data-workspace-pick` on a row is what the script reads. A
single workspace draws no chevron and no list: it is the default.

The script keeps the picker's choice in this browser and narrows
`nav.folders` to it. The page's own workspace wins over the remembered one.
