<section class="block dash-processes">
	<div class="block-head">
		<h3>Claude processes</h3>
		<span class="dash-stats"><b>{data_processes.count}</b> live</span>
	</div>
{if $data_processes.rows}	<div class="table-wrap">
	<table class="table">
		<thead><tr><th>Thread</th><th>Who</th><th>State</th><th>PID</th><th>Memory</th></tr></thead>
		<tbody>
{foreach $data_processes.rows as $proc}			<tr>
				<td class="key"><a href="{proc.href}">{proc.question}</a></td>
				<td>{proc.user}</td>
				<td><span class="badge {proc.tone}">{proc.state}</span></td>
				<td class="mono">{proc.pid}</td>
				<td class="nowrap">{proc.memory}</td>
			</tr>
{/foreach}		</tbody>
	</table>
	</div>
{else}	<p class="faint">No Claude process is up. One starts with a thread's first turn and stops after ten idle minutes.</p>
{/if}
</section>
