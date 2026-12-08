{eval $data_head = $data.head}
{include components/page-head.tpl}
{if $data.note}<div class="alert bad" role="alert"><b>{data.note.pipelines} {data.note.says} errors</b> in {foreach $data.note.workspaces as $i => $ws}{if $i}, {/if}<a href="{ws.href}">{ws.name}</a>{/foreach}. {data.note.lists} them.</div>
{/if}
{if $data.dashboard}
<p id="dashboard-live" class="visually-hidden" aria-live="polite"></p>
{eval $dashboard = $data.dashboard}
{eval $days = $dashboard.days}
{eval $rail = $dashboard.rail}
{eval $table = $dashboard.table}
{eval $panel = $dashboard.panel}
{eval $activity = $dashboard.activity}
{eval $processes = $dashboard.processes}
{eval $status = $dashboard.status}
{eval $day = $dashboard.day}
{eval $view = $dashboard.view}
{eval $folder = $dashboard.folder}
{include dashboard.tpl}
{else}
<div data-processes-block="table">{eval $data_processes = $data.processes}{include processes.tpl}</div>
{foreach $data.workspaces as $ws}
<section class="dash-group">
	<div class="block-head">
		<h3><i class="ic ic-{ws.icon}" aria-hidden="true"></i> <a href="{ws.href}">{ws.title}</a></h3>
		<span class="dash-stats" title="{ws.stats.title}">24h <b>{ws.stats.day}</b>{if $ws.stats.day_bad}<span class="bad">/{ws.stats.day_bad}</span>{/if} <span class="dash-sep">|</span> 7d <b>{ws.stats.week}</b>{if $ws.stats.week_bad}<span class="bad">/{ws.stats.week_bad}</span>{/if}</span>
	</div>
{eval $data_rows = $ws.runs}{include work-table.tpl}
</section>
{else}
<p class="faint">No workspaces yet. Add one under Settings.</p>
{/foreach}
{/if}
