# recents

Input scope: `data`, the right rail: the latest runs and workflow runs by
anyone, grouped by when they started.

| Field                     | Type   | What it is                                      |
|---------------------------|--------|-------------------------------------------------|
| `href`                    | string | Where the label and the last slot go            |
| `groups`                  | list   | The groups, newest first                        |
| `groups[].label`          | string | What the group heading says                     |
| `groups[].entries`        | list   | The runs of the group                           |
| `entries[].href`          | string | The run or the workflow, without the base       |
| `entries[].className`     | string | The rail entry's classes, the state among them  |
| `entries[].name`          | string | The job's name, the workflow's, or `@user` for a thread |
| `entries[].place`         | string | Where it ran, or the job for a thread's run     |
| `entries[].icon`          | string | A sprite symbol for the line under the name, "" for none |
| `entries[].state`         | string | The run state, which colours the avatar's border |
| `entries[].ended`         | bool   | Whether the run is over                         |
| `entries[].act`           | string | `play` or `eye`, the icon for what the reader may do |
| `entries[].flow`          | bool   | Whether the entry is a workflow run             |
| `entries[].thread`        | bool   | Whether the entry is a thread                   |
| `entries[].children`      | int    | The replies or runs the entry holds, hidden at zero |
| `entries[].context`       | string | The share of the context window a thread used, "" otherwise |
| `entries[].avatar`        | object | Who started it, from `Task\Who::avatar()`       |

The avatar leads the row and its border takes the state's colour. The reply
count and the context share sit at the row's end.

The last slot is the script's: it puts "All runs" in the last slot that fits
when the rail cannot show every entry.

The groups arrive with the `runs` module, which owns the run table. Until then
`groups` is empty and the component draws the empty line.
