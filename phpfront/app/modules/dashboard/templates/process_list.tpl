<ul class="dash-procs">
{foreach $data_processes.rows as $proc}	<li class="dash-proc">
		<span class="badge {proc.tone}">{proc.state}</span>
		<span class="dash-proc-main">
			{if $proc.href}<a class="dash-proc-title" href="{proc.href}">{proc.title}</a>{else}<span class="dash-proc-title">{proc.title}</span>{/if}
			<span class="dash-proc-meta"><span class="who-ran">{eval $data_user = $proc.who.user}{include components/user.tpl}</span> · {proc.workspace} · {proc.detail}</span>
		</span>
		<span class="dash-proc-actions">
{if $proc.restart}			<button class="btn btn-xs" type="button" data-restart="{proc.restart}" data-confirm="Restart from this reply? It and every message after it are removed, and the question is asked again." data-confirm-ok="Restart">Restart</button>
{elseif $proc.rerun}			<button class="btn btn-xs" type="button" data-rerun="{proc.rerun}">Rerun</button>
{/if}{if $proc.kind === "claude"}			<button class="btn btn-xs" type="button" data-stop-thread="{proc.stop}">Stop</button>
			<button class="btn btn-xs btn-danger" type="button" data-kill-thread="{proc.stop}">Kill</button>
{elseif $proc.kind === "run"}			<button class="btn btn-xs" type="button" data-stop="{proc.stop}">Stop</button>
			<button class="btn btn-xs btn-danger" type="button" data-kill="{proc.stop}">Kill</button>
{/if}		</span>
	</li>
{else}	<li class="faint">Nothing is running.</li>
{/foreach}</ul>
