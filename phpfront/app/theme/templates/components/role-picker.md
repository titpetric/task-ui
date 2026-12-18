# role-picker

Input scope: `data_role`, from `Task\RolePicker::field()`.

| Field      | Type   | What it is                                      |
|------------|--------|-------------------------------------------------|
| `id`       | string | The select's id, paired with its label          |
| `name`     | string | The form field name, `role`                     |
| `label`    | string | The field label                                 |
| `help`     | string | The line under the select                       |
| `options`  | list   | One option per role: `value`, `label`, `selected` |
| `disabled` | bool   | Whether the select is off                       |

One role picker for the user forms: admin, runner and viewer are the three
roles, and admin is a choice of the select rather than a separate checkbox.
