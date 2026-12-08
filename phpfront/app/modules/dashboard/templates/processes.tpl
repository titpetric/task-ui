<section class="block dash-processes">
	<div class="block-head">
		<h3>Processes</h3>
		<span class="dash-stats"><b>{data_processes.count}</b> in flight{if $data_processes.killed} · <b class="bad">{data_processes.killed}</b> ended{/if}</span>
	</div>
{if $data_processes.rows}	<div class="table-wrap">
	<table class="table processes">
		<thead><tr><th>Process</th><th>Workspace</th><th>Who</th><th>State</th><th>PID</th><th>Active / memory</th><th class="actions">Actions</th></tr></thead>
		<tbody>
{foreach $data_processes.rows as $proc}			<tr>
				<td class="key"><a href="{proc.href}">{proc.title}</a></td>
				<td>{if $proc.workspaceHref}<a href="{proc.workspaceHref}">{proc.workspace}</a>{else}{proc.workspace}{/if}</td>
				<td><span class="who-ran">{eval $data_user = $proc.who.user}{include components/user.tpl}</span></td>
				<td><span class="badge {proc.tone}">{proc.state}</span></td>
				<td class="mono">{proc.pid}</td>
				<td class="nowrap">{proc.detail}{if $proc.memory} · {proc.memory}{/if}</td>
				<td class="actions">
					<a class="btn btn-xs" href="{proc.href}"{if $proc.kind === "run"} data-attach="{proc.id}"{/if}>Attach</a>
{if $proc.restart}					<button class="btn btn-xs" type="button" data-restart="{proc.restart}" data-confirm="Restart from this reply? It and every message after it are removed, and the question is asked again." data-confirm-ok="Restart">Restart</button>
{elseif $proc.rerun}					<button class="btn btn-xs" type="button" data-rerun="{proc.rerun}">Rerun</button>
{/if}{if $proc.kind === "claude"}					<button class="btn btn-xs" type="button" data-stop-thread="{proc.stop}">Stop</button>
					<button class="btn btn-xs btn-danger" type="button" data-kill-thread="{proc.stop}">Kill</button>
{elseif $proc.kind === "run"}					<button class="btn btn-xs" type="button" data-stop="{proc.stop}">Stop</button>
					<button class="btn btn-xs btn-danger" type="button" data-kill="{proc.stop}">Kill</button>
{/if}				</td>
			</tr>
{/foreach}		</tbody>
	</table>
	</div>
{else}	<p class="faint">Nothing is running.</p>
{/if}
</section>
