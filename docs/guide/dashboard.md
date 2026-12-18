# Dashboard

The first item in the sidebar. The TaskUI logo in the header goes to the instance root, `/`, and the workspace name in the header goes to that workspace's dashboard, `/w/<workspace>`. It shows every run in progress.

![The dashboard](https://cdn.si/titpetric/task-ui/docs/assets/dashboard-dark.png)

## Running now

Every run in progress as a tile: the folder and job, the title its terminal set, if any, how many windows watch it, who started it, and its terminal as it looks right now, redrawn every two seconds. Click a tile to open a window on the run: runners can type into it and end it, viewers watch.

The tiles follow the runs as they happen, with no reload: a run that starts adds its tile, one that ends marks it, and a title the run sets changes on its tile as it does. When nothing runs, the section says so.

Each tile's terminal is also a URL of its own, `/api/runs/{id}/frame.svg` as a picture or `/api/runs/{id}/frame.txt` as text, for a wall screen or a script.

## Processes

Under the tiles, one row per process: every automation in flight and every live Claude session. A row says what the process is, its workspace, who started it, its state, its PID, how long it has run or the resident memory its process group holds, and its actions.

The last column is always actions, each a `.btn-xs` control: **Attach** opens the run window or the thread, **Stop** ends the process and lets it settle, **Kill** ends it now. An idle prompt session is a process but not a run, so its actions end the session rather than a run. The list refreshes while the page is open.

A reader sees their own sessions; an admin sees every one. A workspace dashboard lists only that workspace's processes; `/` lists every process the reader may see. A session starts with its thread's first turn and stops after ten idle minutes, or when it passes `TASK_UI_AGENT_MEM_LIMIT`.

The rules this page and `/runs` hold to are in [The operational dashboard](../decisions/operational-dashboard.md).

---

Next: [Inventory](inventory.md) · Back to the [contents](../README.md)
