<div id="dashboard-table" class="dash-table">
	<div class="dash-tools">
		<h2>{data_table.day}</h2>
		<nav class="dash-views" aria-label="Table view">
			<a class="{data_table.plain_class}" href="{data_table.plain_href}" hx-get="{data_table.plain_hx}" hx-target="#dashboard" hx-select="#dashboard" hx-swap="outerHTML" hx-push-url="true" data-focus-id="view-table"{if $data_table.mode !== "excel"} aria-current="page"{/if}>Table</a>
			<a class="{data_table.excel_class}" href="{data_table.excel_href}" hx-get="{data_table.excel_hx}" hx-target="#dashboard" hx-select="#dashboard" hx-swap="outerHTML" hx-push-url="true" data-focus-id="view-excel"{if $data_table.mode === "excel"} aria-current="page"{/if}>Excel</a>
		</nav>
	</div>
{if $data_table.mode === "excel"}
{eval $data_excel = $data_table.excel}{include dashboard_excel.tpl}
{else}
	<div class="table-wrap">
	<table class="table dash-agents">
		<thead><tr><th>Agent</th><th class="num">Day</th><th class="num">Failed</th><th class="num">7d</th><th class="num">Success</th><th class="num">Files</th><th>Last active</th></tr></thead>
		<tbody>
{foreach $data_table.rows as $row}		<tr style="--agent-color: {row.color}">
			<td class="key"><span class="agent-dot" aria-hidden="true"></span> {eval $data_user = $row.who}{include components/user.tpl}</td>
			<td class="num"><b>{row.day_runs}</b></td>
			<td class="num">{if $row.day_failed}<span class="bad">{row.day_failed}</span>{else}-{/if}</td>
			<td class="num">{row.week_runs}</td>
			<td class="num">{row.success}</td>
			<td class="num">{row.artifacts}</td>
			<td class="nowrap" title="{row.last_stamp}">{row.last_ago}</td>
		</tr>
{else}		<tr class="empty"><td colspan="7">No acts in this day.</td></tr>
{/foreach}		</tbody>
	</table>
	</div>
{/if}
</div>
