# sidebar-workspace-views

Input scope: `data`, the workspace picker scope from `Task\Chrome::spaces()`,
for the views and workflows that stay in the sidebar.

| Field      | Type   | What it is                                                |
|------------|--------|-----------------------------------------------------------|
| `views`    | list   | The selected workspace's own pages, each `title`, `href` and `active` |
| `current`  | string | The workspace the page belongs to                         |

It also reads `chrome.path` and `chrome.workflows`: the views draw on the
index alone, and the workflows draw under them when the reader may see any.
The picker itself is `header-workspace-picker`, in the site header.
