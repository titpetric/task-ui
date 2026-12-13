# Workflows

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_workflows lists the workflows the reader may see, each with the schedules that start it and how its last run ended, and under them the newest runs of any of them.

A workflow the reader may not see every folder of is not listed at all, so the page and the sidebar hold the same set: Task\Workflow::visible decides it once.

## Pages

| Method | Path                                       | Answered by                                      |
|--------|--------------------------------------------|--------------------------------------------------|
| `GET`  | `/w/{workspace}/workflows/{id}`            | [`mod_workflow.php`](mod_workflow.php)           |
| `GET`  | `/workflows/{id}`                          | [`mod_workflow.php`](mod_workflow.php)           |
| `GET`  | `/w/{workspace}/workflows/{id}/edit`       | [`mod_workflow_edit.php`](mod_workflow_edit.php) |
| `GET`  | `/workflows/{id}/edit`                     | [`mod_workflow_edit.php`](mod_workflow_edit.php) |
| `GET`  | `/w/{workspace}/workflows/new`             | [`mod_workflow_new.php`](mod_workflow_new.php)   |
| `GET`  | `/workflows/new`                           | [`mod_workflow_new.php`](mod_workflow_new.php)   |
| `GET`  | `/w/{workspace}/workflows/{id}/runs/{run}` | [`mod_workflow_run.php`](mod_workflow_run.php)   |
| `GET`  | `/workflows/{id}/runs/{run}`               | [`mod_workflow_run.php`](mod_workflow_run.php)   |
| `GET`  | `/w/{workspace}/workflows`                 | [`mod_workflows.php`](mod_workflows.php)         |
| `GET`  | `/workflows`                               | [`mod_workflows.php`](mod_workflows.php)         |

## Operations

### `Runs`

Runs reads the workflow_run table and its steps: the runs of every workflow, newest first, one workflow's own a page at a time, and which folders a run touched. The table is this module's, as are the workflow and its steps, which Task\Workflows\Workflows reads.

| Method                              | What it does                                                                                                                                                                                                                                                                                                                                                                        |
|-------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `scope($keyword)`                   | scope narrows a query by the workspace, at the keyword the caller is at.                                                                                                                                                                                                                                                                                                            |
| `get($id)`                          | get is one workflow run of the workspace by ID, or null.                                                                                                                                                                                                                                                                                                                            |
| `latest($limit = 20)`               | latest is the runs of every workflow, newest first.                                                                                                                                                                                                                                                                                                                                 |
| `listByWorkflow($id, $filter = [])` | listByWorkflow is one workflow's runs, newest first, a page at a time: limit of them, older than the run `before` names or newer than the one `after` names. A page read after a cursor reads up from it, oldest first, and is turned back over here: the rows either side of a cursor are the newer ones, and LIMIT takes from the top. A cursor on a row that is gone keeps none. |
| `steps($id)`                        | steps is a workflow run's steps, in order.                                                                                                                                                                                                                                                                                                                                          |
| `sees($user, $id, $depth = 0)`      | sees reports whether a user sees every folder a workflow run ran in, through the steps of the workflow runs it started. A user who sees every folder is answered without a query: the rail reads a few hundred runs and the recursion is one statement per run.                                                                                                                     |
| `visible($user, $limit)`            | visible is the latest runs a user sees, newest first, at most limit of them.                                                                                                                                                                                                                                                                                                        |
| `byUser($viewer, $name, $limit)`    | byUser is the latest workflow runs one user started that another sees, newest first, at most limit of them, which a profile lists. The user is not a column of the query but a test over the window, as the Go page reads it: the window is the latest SCAN runs by anyone, and a user who started none of them has an empty list rather than an older run of theirs.               |
| `rows($found)`                      | rows turns what the database answered into workflow runs.                                                                                                                                                                                                                                                                                                                           |
| `hydrate($row)`                     | hydrate is one row as a workflow run, its timestamps the text the column holds.                                                                                                                                                                                                                                                                                                     |

### `Workflows`

Workflows reads the workflow table and its steps: every workflow by name, one by ID, the steps of one in order, and the workflows a step of one runs. The table is this module's. What a page asks of a workflow - who its runs run as, whether the reader may start it, which step stops them - is Task\Workflow, which asks here for the rows. Nothing here writes. Every form of the workflow pages calls /api/workflows from the browser, so Create, Update and Delete stay in storage/workflow_storage.go.

| Method            | What it does                                                                                                                                                                                                                                                                                                                   |
|-------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `scope($keyword)` | scope narrows a query by the workspace, at the keyword the caller is at.                                                                                                                                                                                                                                                       |
| `all()`           | all is every workflow of the workspace, by name.                                                                                                                                                                                                                                                                               |
| `get($id)`        | get is one workflow of the workspace by ID, or null.                                                                                                                                                                                                                                                                           |
| `steps($id)`      | steps is a workflow's step rows, in order.                                                                                                                                                                                                                                                                                     |
| `refs($id)`       | refs is the workflows the steps of one run, in order.                                                                                                                                                                                                                                                                          |
| `stepsIn($id)`    | stepsIn is the workflow steps a folder and the folders inside it name, each said as its kind, its folder and the workflow it belongs to: what a move of the project leaves where it was. An ID may hold the underscore LIKE matches any character with, so the match is on the ID itself or on the ID and a slash as a prefix. |
| `allSteps()`      | allSteps is every workflow's steps, in position order, by workflow ID.                                                                                                                                                                                                                                                         |
| `named()`         | named is every workflow by ID: its name, the user its runs run as, and the user row's name where the workflow names one. A workflow with no run as user, or one whose user is gone, runs as whoever starts it, which a schedule names itself.                                                                                  |

---

The operations are the classes of `storage/` and `code/`, which hold every statement and every rule this module runs.
