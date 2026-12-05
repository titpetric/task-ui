<div class="table-wrap dash-excel">
<table class="table">
	<thead><tr><th>Agent</th>
{foreach $data_excel.days as $day}		<th class="num" title="{day.title}">{day.label}</th>
{/foreach}		<th class="num">Total</th></tr></thead>
	<tbody>
{foreach $data_excel.rows as $row}		<tr>
			<th scope="row" class="key"><span class="agent-dot" style="--agent-color: {row.color}" aria-hidden="true"></span> {if $row.href}<a href="{row.href}">{row.name}</a>{else}{row.name}{/if}</th>
{foreach $row.cells as $cell}			<td class="num hit-{cell.level}" title="{cell.title}">{if $cell.runs}{cell.runs}{else}<span class="faint">-</span>{/if}</td>
{/foreach}			<td class="num"><b>{row.total}</b></td>
		</tr>
{else}		<tr class="empty"><td colspan="16">No acts in the last fourteen days.</td></tr>
{/foreach}	</tbody>
	<tfoot><tr><th>All agents</th>
{foreach $data_excel.totals as $sum}		<td class="num">{sum.count}</td>
{/foreach}		<td class="num">-</td></tr></tfoot>
</table>
</div>
