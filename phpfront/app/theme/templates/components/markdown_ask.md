# markdown_ask

Input scope: `data_form`, one parsed ask block from `Task\Form::block()`.

| Field           | Type   | What it is                                              |
|-----------------|--------|---------------------------------------------------------|
| `err`           | string | Parse error; drawn as an alert in place of the form       |
| `title`         | string | Line above the fields                                   |
| `subtitle`      | string | Faint line under the title                              |
| `context`       | string | Paragraph that says why the question is asked            |
| `prerequisites` | list   | Lines shown above the fields                            |
| `sections`      | list   | `title`, `description` and `fields`, in declaration order |
| `fields`        | list   | One field per input, with `key`, `label`, `component`, `kind`, `value`, `options`, `required`, `when`, `hidden` and other flags |
| `note`          | string | Note ID in `data-note`                                  |
| `index`         | int    | Ask block index in `data-block`                         |
| `folder`        | string | Job folder when the submit runs a release job           |
| `dir`           | string | Directory under the job folder                          |
| `job`           | string | Job ID when the submit runs a release job               |
| `prompt`        | string | Prompt when the submit answers the asking agent         |
| `label`         | string | Submit button text                                      |

The form rendered in place of a note or reply `ask` fence. Validation of the
dialect lives in `Task\Form`; `task-ui.js` drives the conditional fields and
the submit path. Each input component has one branch in this template and
shared form styling comes from `forms.css`.
