<div class="table-wrap">
<table class="table">
	<thead><tr><th>Started</th><th>Task</th><th>Place</th><th>By</th><th>Took</th><th>Result</th></tr></thead>
	<tbody>
{foreach $data_rows as $row}		<tr data-run-id="{row.id}">
			<td class="nowrap" title="{row.stamp}">{row.ago}</td>
			<td class="key" title="{row.command}">{if $row.href}<a href="{row.href}">{if $row.icon}<i class="ic ic-{row.icon}" aria-hidden="true"></i> {/if}{row.task}</a>{else}{if $row.icon}<i class="ic ic-{row.icon}" aria-hidden="true"></i> {/if}{row.task}{/if}</td>
			<td>{if $row.place_href}<a href="{row.place_href}">{row.place}</a>{else}{row.place}{/if}</td>
			<td>{eval $data_user = $row.who.user}{include components/user.tpl}</td>
			<td class="nowrap">{row.took}</td>
			<td>{eval $data_state = $row.state}{include components/state.tpl}</td>
		</tr>
{else}		<tr class="empty"><td colspan="6">No runs.</td></tr>
{/foreach}	</tbody>
</table>
</div>
