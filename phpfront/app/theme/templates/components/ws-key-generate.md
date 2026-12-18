# ws-key-generate

Input scope: `data_wsgen`, from `Task\Key::wsGenerate()`.

| Field     | Type   | What it is                                            |
|-----------|--------|-------------------------------------------------------|
| `api`     | string | The endpoint the form posts to, at the API's own root |
| `next`    | string | Where the script goes once the key is added           |
| `dialog`  | bool   | The form is in a dialog, which draws its heading      |
| `target`  | string | Who the key is for, in the sentence: `of <folder>`    |
| `prefix`  | string | The key name prefix, such as `workspace_<folder>`     |
| `dir`     | string | The key folder the key is written to                  |
| `comment` | string | What the Comment field opens with                     |
| `foot`    | object | The row of Cancel and the submit, for `ws-key-foot`   |

Whose runs get the key is no field: it is a key of this workspace or user, so
every run of that workspace or user gets it and there is nothing left to
choose.

The heading and the sentence are the dialog's. The standalone pages
`key_generate.tpl` and `key_upload.tpl` duplicate the same fields and write
their own head and form foot.
