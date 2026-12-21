# filters

Input scope: `data_filters`, from `Task\Filters::data()`.

| Field          | Type   | What it is                                            |
|----------------|--------|-------------------------------------------------------|
| `action`       | string | The URL the GET form posts to                         |
| `class`        | string | The form's class                                      |
| `submit`       | string | The submit button's label                             |
| `fields`       | list   | The visible fields                                    |
| `advanced`     | list   | The fields under the Filters fold                     |
| `hidden`       | list   | Hidden name and value pairs                           |
| `clear`        | string | The reset link, empty for none                        |
| `clearLabel`   | string | The reset link's label                                |
| `details`      | bool   | Whether the advanced fields sit in a details fold     |
| `detailsLabel` | string | The fold's summary                                    |
| `open`         | bool   | Whether the fold opens                                |
| `detailed`     | bool   | Whether the fold shows the active badge               |
| `htmx`         | bool   | Whether the form swaps the runs view in place         |
| `datalist`     | list   | Suggestion lists, each with `id` and `values`         |
| `moreClass`    | string | The fold's class                                      |
| `fieldsClass`  | string | The advanced fields' class                            |
| `actionsClass` | string | The advanced actions' class                           |

Each field has `name`, `label`, `type`, `value`, `id`, `class`, `labelClass`,
`placeholder`, `aria`, `shortcut`, `title`, `list`, `empty` and `options`.
