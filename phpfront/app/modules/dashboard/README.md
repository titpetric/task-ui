# Dashboard

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_dashboard is the page the instance opens on: the latest work of every workspace, and the same work by the user who ran it.

The two tabs read the run table: a section lists the runs of the last seven days the reader may see, and the badge beside its heading counts them.

## Pages

| Method | Path | Answered by                              |
|--------|------|------------------------------------------|
| `GET`  | `/`  | [`mod_dashboard.php`](mod_dashboard.php) |

## The data model

No page of this module reads a table of its own. The chrome every page draws reads the instance's, which `docs/phpfront.md` lists once.

## Operations

### `Stats`

Stats sums the run table for the dashboard: one row per folder, job and user that ran in the last seven days, with the day and the week counted. The sums are SQL and the permission filter is the page's, because the rule that hides a run reads three columns and the grouping keeps them.

| Method     | What it does                                                                                                                          |
|------------|---------------------------------------------------------------------------------------------------------------------------------------|
| `totals()` | totals is one row per folder, job, user and name started in the window: the runs and the failures of the last day and the last seven. |

---

The tables come from `tables()` on `mod_dashboard`. The operations are the classes of `storage/`, which hold every statement this module runs.
