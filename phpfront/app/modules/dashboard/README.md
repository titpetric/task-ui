# Dashboard

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_dashboard is the page a workspace opens on: one row per agent, the acts of a day, and the last fourteen days as the date navigation.

The instance page at / lists the workspaces and their latest work. A workspace page reads only that workspace's runs, and answers a fragment for every region htmx swaps: the dashboard, and the panel of one user.

## Pages

| Method | Path                                 | Answered by                              |
|--------|--------------------------------------|------------------------------------------|
| `GET`  | `/`                                  | [`mod_dashboard.php`](mod_dashboard.php) |
| `GET`  | `/w/{workspace}`                     | [`mod_dashboard.php`](mod_dashboard.php) |
| `GET`  | `/w/{workspace}/dashboard`           | [`mod_dashboard.php`](mod_dashboard.php) |
| `GET`  | `/w/{workspace}/dashboard/user/{id}` | [`mod_dashboard.php`](mod_dashboard.php) |

## The data model

No page of this module reads a table of its own. The chrome every page draws reads the instance's, which `docs/phpfront.md` lists once.

## Operations

### `Stats`

Stats sums the run table for the dashboard: one row per folder, job and user that ran in the last seven days, with the day and the week counted. The sums are SQL and the permission filter is the page's, because the rule that hides a run reads three columns and the grouping keeps them.

| Method                 | What it does                                                                                                                          |
|------------------------|---------------------------------------------------------------------------------------------------------------------------------------|
| `totals()`             | totals is one row per folder, job, user and name started in the window: the runs and the failures of the last day and the last seven. |
| `calendar($days = 14)` | calendar is the day keys of the last days, oldest first, as YYYY-MM-DD in UTC.                                                        |
| `shift($day, $days)`   | shift is a day key moved by days, as the database counts a calendar.                                                                  |
| `daily($days = 14)`    | daily is one row per day, folder, job and user in the window: the runs, the failures and the last start of each.                      |
| `artifacts($days = 7)` | artifacts is how many artifacts each user wrote in the window, by name.                                                               |

---

The tables come from `tables()` on `mod_dashboard`. The operations are the classes of `storage/`, which hold every statement this module runs.
