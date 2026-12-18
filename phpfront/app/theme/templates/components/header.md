# header

Input scope: `data`, the chrome scope from `Task\Chrome::data()`.

| Field             | Type   | What it is                                      |
|-------------------|--------|-------------------------------------------------|
| `base`            | string | The path the application is mounted at          |
| `user.name`       | string | The reader's name                               |
| `user.role`       | string | The role the reader acts with                   |
| `user.initials`   | string | The one or two letters the avatar draws         |
| `settings`        | bool   | Whether any step of the settings opens for them |
| `workspacePicker` | map    | The workspace picker `header-workspace-picker` reads |

The TaskUI logo links to `{base}/`, the instance root, out of any workspace.
The workspace picker sits beside it and draws through `header-workspace-picker`:
a workspace name links to its dashboard, and the arrow opens the switch list.
The notes bell and the user menu follow.

The logout form posts to `/logout`, which is the Guard's and not this
application's: the session is minted and read outside the base.

When the reader holds `prompt/edit`, `prompt/view` and `note/view`, the
instance has Claude and the page names a prompt folder, the header carries the
`data-prompt-*` attributes with where the header's prompt asks.
