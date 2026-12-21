# user-ssh-blocks

Input scope: `data_user_ssh`.

| Field     | Type   | What it is                                      |
|-----------|--------|-------------------------------------------------|
| `blocks`  | list   | Sections, each with `id`, `block` and `rows`    |
| `dialogs` | object | The key dialogs, from `Task\Key::wsDialogs()`   |

The SSH key sections of a profile, a user's edit page and a user's settings
page, each a block head over a key table, followed by the shared key dialogs.
