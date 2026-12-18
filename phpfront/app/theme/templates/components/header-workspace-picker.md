# header-workspace-picker

Input scope: `data`, the workspace picker, which `Task\Chrome::spaces()`
builds: every named workspace the reader may see, in the sidebar's order, with
its projects and folders counted.

| Field        | Type   | What it is                                                |
|--------------|--------|-----------------------------------------------------------|
| `spaces`     | list   | The workspaces, each a row of the switch list             |
| `here`       | string | The workspace the page is about, "" for none              |
| `current`    | string | The workspace the page belongs to                         |
| `selected`   | map    | The current workspace's row, null when there is none      |
| `multiple`   | bool   | Whether there is more than one workspace to switch to     |
| `count`      | int    | How many workspaces the reader may see                    |
| `countLabel` | string | The count as prose, such as `2 workspaces`                |

A row carries `id`, `title`, `icon`, `href`, `projects`, `folders`,
`projectsLabel` and `foldersLabel`. The header draws the selected workspace's
name and counts as a link to `{base}{selected.href}`, its dashboard. On a page
with no selected workspace it draws `countLabel` as plain text and no link.
The arrow beside it is the `<summary>` of `.workspace-switch`, and opens the
`.workspace-options` list of `.workspace-option` rows. The script stores an
option's workspace with `PUT /api/me/settings` and then opens its `href`.

The switch keeps its arrow button as a separate control from the workspace
link, so a click on the name navigates instead of toggling the list. Escape
closes the list and returns focus to the arrow; the arrow keys move through
its options.
