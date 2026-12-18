# ws-key-foot

Input scope: `data_wsfoot`, the foot of a key dialog form, from
`Task\Key::wsFoot()`.

| Field    | Type   | What it is                                             |
|----------|--------|--------------------------------------------------------|
| `dialog` | bool   | The form sits in a dialog, so Cancel closes it         |
| `cancel` | string | Where Cancel goes on a page of its own, with the mount |
| `label`  | string | What the submit button says                            |

The two dialog forms that add a key to a workspace or user end in this row
with `btn-sm` Cancel and submit buttons. In a dialog Cancel closes it and goes
nowhere, so the link is a button there and an `a` on a page. The standalone
pages `key_generate.tpl` and `key_upload.tpl` draw their own form-foot.
