# Scheduled

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_schedules lists what runs on a cron expression, the jobs and the workflows; adding one and changing one are the add and edit pages.

The page is read only. Every form on it calls /api/schedules from the browser, so the markup carries the data-* attributes task-ui.js drives and nothing here writes.

## Pages

| Method | Path                                 | Answered by                                      |
|--------|--------------------------------------|--------------------------------------------------|
| `GET`  | `/w/{workspace}/schedules/add`       | [`mod_schedule_add.php`](mod_schedule_add.php)   |
| `GET`  | `/schedules/add`                     | [`mod_schedule_add.php`](mod_schedule_add.php)   |
| `GET`  | `/w/{workspace}/schedules/edit/{id}` | [`mod_schedule_edit.php`](mod_schedule_edit.php) |
| `GET`  | `/schedules/edit/{id}`               | [`mod_schedule_edit.php`](mod_schedule_edit.php) |
| `GET`  | `/w/{workspace}/schedules`           | [`mod_schedules.php`](mod_schedules.php)         |
| `GET`  | `/schedules`                         | [`mod_schedules.php`](mod_schedules.php)         |

## Operations

### `Catalogue`

Catalogue is what a schedule's form offers: the folders and jobs the reader may run, and the workflows every folder of whose steps the reader sees. A job is offered where the reader may run it, which takes the allow list of the job and of its folder together, and a folder where it holds one such job. A schedule is written with the job's ID and the picker shows its name, which differ on a folder that follows more than one convention. The jobs that run a command on a host belong to no catalogue, so they come last and in a group of their own, and the root comes with them: a reader with the hosts permission is offered it even where it holds no other job.

| Method                                         | What it does                                                                                                                                                                                                                                                                             |
|------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `of($chrome, $pickFolder = "", $pickJob = "")` | of is the folders, the jobs and the hosts a schedule may name, with the folder and the job a query named selected. A job query with no folder names a folder by being in it, so the two are read together: the folder is the one the job was found in, and the host jobs are the root's. |
| `picked($folder, $job, $jobs)`                 | picked is the folder a job names: the folder the query named, or the one the job was found in where the query named only the job.                                                                                                                                                        |
| `workflows($chrome)`                           | workflows is the workflows the reader may schedule, each named as its own name or its ID where it has none.                                                                                                                                                                              |
| `visible($chrome, $workflows)`                 | visible is the workflows the reader may see: those every folder of whose steps they see, the steps of a workflow a step runs included.                                                                                                                                                   |

### `Lookup`

Lookup is what the schedules page reads of the one table it does not own: the workflows a schedule may start, with the user they run as and the folders their steps name. The rows are the workflows module's and this asks that module for them; which workflow a schedule may start is the schedules page's question.

| Method                 | What it does                                                                                                                                                                                                                                                                                                                                                                                     |
|------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `workflows()`          | workflows is every workflow by ID: its name, the user its runs run as, and the folders its steps name. A workflow with no run as user, or one whose user is gone, runs as whoever starts it, which the schedule names itself.                                                                                                                                                                    |
| `steps()`              | steps is every workflow's steps, in position order, by workflow ID.                                                                                                                                                                                                                                                                                                                              |
| `folders($steps, $id)` | folders is the folders the steps of a workflow name, the steps of a workflow a step runs among them, each workflow walked once. The walk is a queue and not a recursion because the workflows already seen have to be shared across every branch, and a parameter written by a call is not visible to its caller. The order differs from the Go side's depth first walk; what reads it is a set. |
| `kind($step)`          | kind is what a step does, from its fields for a row written without one.                                                                                                                                                                                                                                                                                                                         |

### `Schedules`

Schedules reads the schedule table: every schedule, the ones of a folder and the ones of a workflow. The table is this module's. What a row of it means to a page - whether it is on, what it starts, the cells a table draws - is Task\Schedule. Nothing here writes. The schedules page is read only and its forms call /api/schedules from the browser, so Create, Update, Delete and Due stay in storage/schedule_storage.go.

| Method              | What it does                                                                                                                                                                                                                                                                                         |
|---------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `scope($keyword)`   | scope narrows a query by the workspace, at the keyword the caller is at.                                                                                                                                                                                                                             |
| `all()`             | all is every schedule of the workspace, by folder and job.                                                                                                                                                                                                                                           |
| `byFolder($folder)` | byFolder is the schedules of one folder, by job: the page of a folder counts them and the page of a job lists its own. A schedule of a workflow names no folder, so this is the schedules of jobs and of hosts and nothing else.                                                                     |
| `byWorkflow($id)`   | byWorkflow is the schedules of one workflow, by ID.                                                                                                                                                                                                                                                  |
| `refs($id)`         | refs is the schedules a folder and the folders inside it name, each said as its kind, its folder and its name: what a move of the project leaves where it was. An ID may hold the underscore LIKE matches any character with, so the match is on the ID itself or on the ID and a slash as a prefix. |
| `get($id)`          | get is one schedule by ID, or null.                                                                                                                                                                                                                                                                  |

---

The operations are the classes of `storage/` and `code/`, which hold every statement and every rule this module runs.
