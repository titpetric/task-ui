# confirm

Input scope: none.

The two windows that ask before acting, written once in the shell because any
page may ask.

| Window                   | What opens it         | What it asks                               |
|--------------------------|-----------------------|--------------------------------------------|
| `workflow-input-dialog`  | `data-workflow-input` | Optional input for a workflow's prompt     |
| `confirm-dialog`         | `data-confirm`        | Whether to go ahead with what cannot be undone; `data-confirm-phrase` asks for its words typed first |

The confirm window's text is the opener's, so a row says what it is about to
delete rather than leaving the window to guess. `data-delete` and
`data-empty-tree` also pass the opener's `data-confirm-phrase`: the reader
types those words before OK works, which is what emptying the artifact tree
takes. The other openers ask once and take the answer. Both are empty markup
the script fills; the contract is docs/development.md.
