# The operational dashboard

`/runs` answers what the instance is doing. It is read across every workspace,
and the dashboard answers the same question one workspace at a time. Both pages
are process views, not report builders. The rules below keep a rewrite from
turning them back into a pile of statistics.

## /runs is the instance

`/runs` lists every run the reader may see, from every workspace. It is not the
page of one workspace, and it does not grow a workspace path of its own. A
workspace appears here as a filter value, never as a route.

The filter above the list names a workspace by its first path segment. A
project folder is not a filter: `/runs?workspace=titpetric` keeps every run
under `titpetric/`, and `/runs?workspace=titpetric/saleor` is ignored. The
select is filled from the named workspaces, in the sidebar's order.

Every row reaches its workspace directly, at `/w/{workspace}`. The job cell may
link to a job's page; the workspace cell does not walk through a folder page.

## A click narrows everything below it

A bar in the activity chart is a link to its own window. The click narrows the
run list to that window and redraws the tooling below it for the same window.
The regions swap in place with htmx; the page does not reload, and the filter
form keeps the window in hidden inputs.

The selected bar carries `aria-current` and the selected style. Its link drops
`from` and `to`, so a second click returns the page to the full 30-day
timeframe, the full run list and the tooling's own three windows. The toggle is
the bar itself, not a separate clear button.

A 30-minute window from the day chart shows 24 hourly tooling slots. A bar from
the 24-hour chart shows one hour. A bar from the week chart shows three hours.
The tooling never shows more than the window the reader picked.

## Statistics are charts

A table of numbers above a chart is a second way to read the same thing. The
tooling commands are drawn as ranked horizontal bars: the command, its share of
the window's time, its total and its run count. The run list stays a list; it
is the operational record, not a statistic.

## Tooling groups by tool

A tool invocation is the unit: `git`, `go`, `docker`, `npm`, `atkins`. Every
command a tool ran is inside it, in the charts, the legend and their colours.
The command breakdown is the drill-down under the grouped chart; it never
replaces the grouping. The latest-commands list stays per command because it
names what actually ran.

## The dashboard is a process manager

The dashboard lists one row per process: every automation in flight and every
live Claude session. A row says what the process is, its workspace, who started
it, its state, its process ID, how long it has run or how much memory it holds.
Automation rows are runs the runner holds; Claude rows are live sessions the
board holds.

The last column is always actions. It holds **Attach**, **Stop** and **Kill**,
each a `.btn-xs` control, every time. Attach opens the run window or the
thread; Stop ends the process and lets it settle; Kill ends it now. No action
moves to another column and no row hides its actions behind a menu.

A workspace dashboard shows the processes of that workspace. The instance
dashboard shows every process the reader may see: their own sessions, and every
one for an admin.
