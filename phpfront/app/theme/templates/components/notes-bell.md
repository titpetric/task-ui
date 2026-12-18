# notes-bell

Input scope: the page chrome (`$chrome`); draws only when `$chrome.can['note/view']` is true.

The chat bell in the header. It renders a `details.notes-bell` element with
`data-notes-bell` and an empty menu filled by `task-ui.js` (`#notes-bell-count`,
`#notes-bell-items`). The summary has `aria-haspopup="menu"`,
`aria-label="Chats"` and a hidden reply count badge. No server-side data is
read beyond the permission check.
