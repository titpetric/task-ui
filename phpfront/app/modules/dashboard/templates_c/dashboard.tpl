<?php $_v=&$this->vars;?>
<div id="dashboard" class="dashboard" data-day="<?php echo htmlspecialchars($_v['day'], ENT_QUOTES);?>
" data-view="<?php echo htmlspecialchars($_v['view'], ENT_QUOTES);?>
" data-folder="<?php echo htmlspecialchars($_v['folder'], ENT_QUOTES);?>
">
	<p id="dashboard-status" class="visually-hidden" aria-live="polite"><?php echo htmlspecialchars($_v['status'], ENT_QUOTES);?>
</p>
	<section class="dash-card dash-overview">
<?php $_v['data_days'] = $_v['days'];?>
<section id="dashboard-days" class="dash-days" aria-labelledby="dash-days-h">
	<div class="dash-days-head">
		<h2 id="dash-days-h">Acts by day</h2>
		<p class="dash-stats"><?php echo htmlspecialchars($_v['data_days']['total'], ENT_QUOTES);?>
 acts <span class="dash-sep">|</span> <?php if($_v['data_days']['failed']){?>
<span class="bad"><?php echo htmlspecialchars($_v['data_days']['failed'], ENT_QUOTES);?>
 failed</span><?php }else{?>
none failed<?php }?></p>
	</div>
	<div class="dash-chart" role="group" aria-label="Acts by day, the last fourteen days">
<?php if(!empty($_v['data_days']['bars']))foreach($_v['data_days']['bars'] as $_v['bar']){?>		<a href="<?php echo htmlspecialchars($_v['bar']['href'], ENT_QUOTES);?>
" hx-get="<?php echo htmlspecialchars($_v['bar']['hx'], ENT_QUOTES);?>
" hx-target="#dashboard" hx-select="#dashboard" hx-swap="outerHTML" hx-push-url="true" data-focus-id="<?php echo htmlspecialchars($_v['bar']['focus'], ENT_QUOTES);?>
" class="<?php echo htmlspecialchars($_v['bar']['class'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['bar']['title'], ENT_QUOTES);?>
"<?php if($_v['bar']['active']){?>
 aria-current="date"<?php }?> aria-label="<?php echo htmlspecialchars($_v['bar']['title'], ENT_QUOTES);?>
"><svg viewBox="0 0 8 34" preserveAspectRatio="none" aria-hidden="true" focusable="false"><rect x="0" y="<?php echo htmlspecialchars($_v['bar']['y'], ENT_QUOTES);?>
" width="8" height="<?php echo htmlspecialchars($_v['bar']['height'], ENT_QUOTES);?>
" rx="1"></rect></svg><span class="dash-day-label"><?php echo htmlspecialchars($_v['bar']['label'], ENT_QUOTES);?>
</span></a>
<?php }?>	</div>
</section>

<?php $_v['data_rail'] = $_v['rail'];?>
<section id="dashboard-rail" class="dash-rail" aria-label="Agents">
<?php if(!empty($_v['data_rail']['rows']))foreach($_v['data_rail']['rows'] as $_v['agent']){?><?php if($_v['agent']['hx']){?>
<a class="<?php echo htmlspecialchars($_v['agent']['class'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['agent']['href'], ENT_QUOTES);?>
" hx-get="<?php echo htmlspecialchars($_v['agent']['hx'], ENT_QUOTES);?>
" hx-target="#dashboard-panel" hx-select="#dashboard-panel" hx-swap="outerHTML" hx-push-url="true" data-focus-id="<?php echo htmlspecialchars($_v['agent']['focus'], ENT_QUOTES);?>
"<?php if($_v['agent']['selected']){?>
 aria-current="true"<?php }?> style="--agent-color: <?php echo htmlspecialchars($_v['agent']['color'], ENT_QUOTES);?>
"><span class="agent-dot" aria-hidden="true"></span><span class="dash-chip-name"><?php echo htmlspecialchars($_v['agent']['name'], ENT_QUOTES);?>
</span><span class="dash-chip-count"><?php echo htmlspecialchars($_v['agent']['count'], ENT_QUOTES);?>
</span><?php if($_v['agent']['running']){?>
<span class="dash-live" title="<?php echo htmlspecialchars($_v['agent']['running'], ENT_QUOTES);?>
 working"></span><?php }?></a>
<?php }else{?>
<span class="dash-chip" style="--agent-color: <?php echo htmlspecialchars($_v['agent']['color'], ENT_QUOTES);?>
"><span class="agent-dot" aria-hidden="true"></span><span class="dash-chip-name"><?php echo htmlspecialchars($_v['agent']['name'], ENT_QUOTES);?>
</span><span class="dash-chip-count"><?php echo htmlspecialchars($_v['agent']['count'], ENT_QUOTES);?>
</span></span>
<?php }?><?php }else{?>

	<p class="faint">No agents ran in the last fourteen days.</p>
<?php }?>
</section>

	</section>
	<div class="dash-grid">
		<section class="dash-card dash-activity">
			<div class="dash-card-head">
				<h2>Project activity</h2>
				<span><?php echo htmlspecialchars($_v['activity']['total'], ENT_QUOTES);?>
 acts<?php if($_v['activity']['failed']){?>
 · <b class="bad"><?php echo htmlspecialchars($_v['activity']['failed'], ENT_QUOTES);?>
 failed</b><?php }?></span>
			</div>
			<ul class="dash-jobs">
<?php if(!empty($_v['activity']['rows']))foreach($_v['activity']['rows'] as $_v['job']){?>				<li class="dash-job">
					<a class="dash-job-name" href="<?php echo htmlspecialchars($_v['job']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['job']['lead'], ENT_QUOTES);?>
</a>
					<span class="dash-job-trail"><?php echo htmlspecialchars($_v['job']['trail'], ENT_QUOTES);?>
</span>
					<span class="dash-job-bar" title="<?php echo htmlspecialchars($_v['job']['title'], ENT_QUOTES);?>
"><i style="width: <?php echo htmlspecialchars($_v['job']['width'], ENT_QUOTES);?>
%"></i><?php if($_v['job']['failed']){?>
<b style="width: <?php echo htmlspecialchars($_v['job']['bad'], ENT_QUOTES);?>
%"></b><?php }?></span>
					<span class="dash-job-count" title="<?php echo htmlspecialchars($_v['job']['title'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['job']['runs'], ENT_QUOTES);?>
</span>
					<span class="badge <?php echo htmlspecialchars($_v['job']['tone'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['job']['state'], ENT_QUOTES);?>
</span>
					<span class="dash-job-ago" title="<?php echo htmlspecialchars($_v['job']['stamp'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['job']['ago'], ENT_QUOTES);?>
</span>
				</li>
<?php }else{?>
				<li class="faint">No runs in the window.</li>
<?php }?>			</ul>
		</section>
		<section class="dash-card dash-processes">
			<div class="dash-card-head">
				<h2>Processes</h2>
				<span><?php echo htmlspecialchars($_v['processes']['count'], ENT_QUOTES);?>
 in flight<?php if($_v['processes']['killed']){?>
 · <b class="bad"><?php echo htmlspecialchars($_v['processes']['killed'], ENT_QUOTES);?>
 ended</b><?php }?></span>
			</div>
			<div class="dash-scroll" data-processes-block="list"><?php $_v['data_processes'] = $_v['processes'];?>
<ul class="dash-procs">
<?php if(!empty($_v['data_processes']['rows']))foreach($_v['data_processes']['rows'] as $_v['proc']){?>	<li class="dash-proc">
		<span class="badge <?php echo htmlspecialchars($_v['proc']['tone'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['proc']['state'], ENT_QUOTES);?>
</span>
		<span class="dash-proc-main">
			<?php if($_v['proc']['href']){?>
<a class="dash-proc-title" href="<?php echo htmlspecialchars($_v['proc']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['proc']['title'], ENT_QUOTES);?>
</a><?php }else{?>
<span class="dash-proc-title"><?php echo htmlspecialchars($_v['proc']['title'], ENT_QUOTES);?>
</span><?php }?>
			<span class="dash-proc-meta"><span class="who-ran"><?php $_v['data_user'] = $_v['proc']['who']['user'];?>
<span class="user-ref"><?php if($_v['data_user']['href']){?>
<a class="user-link" href="<?php echo htmlspecialchars($_v['data_user']['href'], ENT_QUOTES);?>
"><?php $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span></a><?php }else{ $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span><?php }?></span>
</span> · <?php echo htmlspecialchars($_v['proc']['workspace'], ENT_QUOTES);?>
 · <?php echo htmlspecialchars($_v['proc']['detail'], ENT_QUOTES);?>
</span>
		</span>
		<span class="dash-proc-actions">
<?php if($_v['proc']['restart']){?>
			<button class="btn btn-xs" type="button" data-restart="<?php echo htmlspecialchars($_v['proc']['restart'], ENT_QUOTES);?>
" data-confirm="Restart from this reply? It and every message after it are removed, and the question is asked again." data-confirm-ok="Restart">Restart</button>
<?php }elseif($_v['proc']['rerun']){?>
			<button class="btn btn-xs" type="button" data-rerun="<?php echo htmlspecialchars($_v['proc']['rerun'], ENT_QUOTES);?>
">Rerun</button>
<?php }?><?php if($_v['proc']['kind'] === "claude"){?>
			<button class="btn btn-xs" type="button" data-stop-thread="<?php echo htmlspecialchars($_v['proc']['stop'], ENT_QUOTES);?>
">Stop</button>
			<button class="btn btn-xs btn-danger" type="button" data-kill-thread="<?php echo htmlspecialchars($_v['proc']['stop'], ENT_QUOTES);?>
">Kill</button>
<?php }elseif($_v['proc']['kind'] === "run"){?>
			<button class="btn btn-xs" type="button" data-stop="<?php echo htmlspecialchars($_v['proc']['stop'], ENT_QUOTES);?>
">Stop</button>
			<button class="btn btn-xs btn-danger" type="button" data-kill="<?php echo htmlspecialchars($_v['proc']['stop'], ENT_QUOTES);?>
">Kill</button>
<?php }?>		</span>
	</li>
<?php }else{?>
	<li class="faint">Nothing is running.</li>
<?php }?></ul>
</div>
		</section>
	</div>
	<details class="dash-card dash-agents"<?php if($_v['panel']['id']){?>
 open<?php }?>>
		<summary>Agents, by day</summary>
		<div class="dash-split">
<?php $_v['data_table'] = $_v['table'];?>
<div id="dashboard-table" class="dash-table">
	<div class="dash-tools">
		<h2><?php echo htmlspecialchars($_v['data_table']['day'], ENT_QUOTES);?>
</h2>
		<nav class="dash-views" aria-label="Table view">
			<a class="<?php echo htmlspecialchars($_v['data_table']['plain_class'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['data_table']['plain_href'], ENT_QUOTES);?>
" hx-get="<?php echo htmlspecialchars($_v['data_table']['plain_hx'], ENT_QUOTES);?>
" hx-target="#dashboard" hx-select="#dashboard" hx-swap="outerHTML" hx-push-url="true" data-focus-id="view-table"<?php if($_v['data_table']['mode'] !== "excel"){?>
 aria-current="page"<?php }?>>Table</a>
			<a class="<?php echo htmlspecialchars($_v['data_table']['excel_class'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['data_table']['excel_href'], ENT_QUOTES);?>
" hx-get="<?php echo htmlspecialchars($_v['data_table']['excel_hx'], ENT_QUOTES);?>
" hx-target="#dashboard" hx-select="#dashboard" hx-swap="outerHTML" hx-push-url="true" data-focus-id="view-excel"<?php if($_v['data_table']['mode'] === "excel"){?>
 aria-current="page"<?php }?>>Excel</a>
		</nav>
	</div>
<?php if($_v['data_table']['mode'] === "excel"){$_v['data_excel'] = $_v['data_table']['excel'];?>
<div class="table-wrap dash-excel">
<table class="table">
	<thead><tr><th>Agent</th>
<?php if(!empty($_v['data_excel']['days']))foreach($_v['data_excel']['days'] as $_v['day']){?>		<th class="num" title="<?php echo htmlspecialchars($_v['day']['title'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['day']['label'], ENT_QUOTES);?>
</th>
<?php }?>		<th class="num">Total</th></tr></thead>
	<tbody>
<?php if(!empty($_v['data_excel']['rows']))foreach($_v['data_excel']['rows'] as $_v['row']){?>		<tr>
			<th scope="row" class="key"><span class="agent-dot" style="--agent-color: <?php echo htmlspecialchars($_v['row']['color'], ENT_QUOTES);?>
" aria-hidden="true"></span> <?php if($_v['row']['href']){?>
<a href="<?php echo htmlspecialchars($_v['row']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['name'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['row']['name'], ENT_QUOTES); }?></th>
<?php if(!empty($_v['row']['cells']))foreach($_v['row']['cells'] as $_v['cell']){?>			<td class="num hit-<?php echo htmlspecialchars($_v['cell']['level'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['cell']['title'], ENT_QUOTES);?>
"><?php if($_v['cell']['runs']){ echo htmlspecialchars($_v['cell']['runs'], ENT_QUOTES); }else{?>
<span class="faint">-</span><?php }?></td>
<?php }?>			<td class="num"><b><?php echo htmlspecialchars($_v['row']['total'], ENT_QUOTES);?>
</b></td>
		</tr>
<?php }else{?>
		<tr class="empty"><td colspan="16">No acts in the last fourteen days.</td></tr>
<?php }?>	</tbody>
	<tfoot><tr><th>All agents</th>
<?php if(!empty($_v['data_excel']['totals']))foreach($_v['data_excel']['totals'] as $_v['sum']){?>		<td class="num"><?php echo htmlspecialchars($_v['sum']['count'], ENT_QUOTES);?>
</td>
<?php }?>		<td class="num">-</td></tr></tfoot>
</table>
</div>

<?php }else{?>

	<div class="table-wrap">
	<table class="table dash-agents">
		<thead><tr><th>Agent</th><th class="num">Day</th><th class="num">Failed</th><th class="num">7d</th><th class="num">Success</th><th class="num">Files</th><th>Last active</th></tr></thead>
		<tbody>
<?php if(!empty($_v['data_table']['rows']))foreach($_v['data_table']['rows'] as $_v['row']){?>		<tr style="--agent-color: <?php echo htmlspecialchars($_v['row']['color'], ENT_QUOTES);?>
">
			<td class="key"><span class="agent-dot" aria-hidden="true"></span> <?php $_v['data_user'] = $_v['row']['who'];?>
<span class="user-ref"><?php if($_v['data_user']['href']){?>
<a class="user-link" href="<?php echo htmlspecialchars($_v['data_user']['href'], ENT_QUOTES);?>
"><?php $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span></a><?php }else{ $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span><?php }?></span>
</td>
			<td class="num"><b><?php echo htmlspecialchars($_v['row']['day_runs'], ENT_QUOTES);?>
</b></td>
			<td class="num"><?php if($_v['row']['day_failed']){?>
<span class="bad"><?php echo htmlspecialchars($_v['row']['day_failed'], ENT_QUOTES);?>
</span><?php }else{?>
-<?php }?></td>
			<td class="num"><?php echo htmlspecialchars($_v['row']['week_runs'], ENT_QUOTES);?>
</td>
			<td class="num"><?php echo htmlspecialchars($_v['row']['success'], ENT_QUOTES);?>
</td>
			<td class="num"><?php echo htmlspecialchars($_v['row']['artifacts'], ENT_QUOTES);?>
</td>
			<td class="nowrap" title="<?php echo htmlspecialchars($_v['row']['last_stamp'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['last_ago'], ENT_QUOTES);?>
</td>
		</tr>
<?php }else{?>
		<tr class="empty"><td colspan="7">No acts in this day.</td></tr>
<?php }?>		</tbody>
	</table>
	</div>
<?php }?>
</div>

<?php $_v['data_panel'] = $_v['panel'];?>
<div id="dashboard-panel" class="<?php echo htmlspecialchars($_v['data_panel']['class'], ENT_QUOTES);?>
" aria-live="polite">
<?php if($_v['data_panel']['empty']){?>

	<p class="faint"><?php echo htmlspecialchars($_v['data_panel']['hint'], ENT_QUOTES);?>
</p>
<?php }else{?>

	<div class="dash-panel-head">
		<h3><span class="agent-dot" style="--agent-color: <?php echo htmlspecialchars($_v['data_panel']['color'], ENT_QUOTES);?>
" aria-hidden="true"></span><?php $_v['data_user'] = $_v['data_panel']['who'];?>
<span class="user-ref"><?php if($_v['data_user']['href']){?>
<a class="user-link" href="<?php echo htmlspecialchars($_v['data_user']['href'], ENT_QUOTES);?>
"><?php $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span></a><?php }else{ $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span><?php }?></span>
</h3>
		<a class="dash-close" href="<?php echo htmlspecialchars($_v['data_panel']['close_href'], ENT_QUOTES);?>
" hx-get="<?php echo htmlspecialchars($_v['data_panel']['close_hx'], ENT_QUOTES);?>
" hx-target="#dashboard-panel" hx-select="#dashboard-panel" hx-swap="outerHTML" hx-push-url="<?php echo htmlspecialchars($_v['data_panel']['close_href'], ENT_QUOTES);?>
" data-focus-id="panel-close">Close</a>
	</div>
	<dl class="dash-facts">
		<div><dt>Acts</dt><dd><?php echo htmlspecialchars($_v['data_panel']['runs'], ENT_QUOTES);?>
</dd></div>
		<div><dt>Failed</dt><dd><?php if($_v['data_panel']['failed']){?>
<span class="bad"><?php echo htmlspecialchars($_v['data_panel']['failed'], ENT_QUOTES);?>
</span><?php }else{?>
0<?php }?></dd></div>
		<div><dt>7d</dt><dd><?php echo htmlspecialchars($_v['data_panel']['week'], ENT_QUOTES);?>
</dd></div>
		<div><dt>Success</dt><dd><?php echo htmlspecialchars($_v['data_panel']['success'], ENT_QUOTES);?>
</dd></div>
		<div><dt>Last active</dt><dd><?php echo htmlspecialchars($_v['data_panel']['last'], ENT_QUOTES);?>
</dd></div>
	</dl>
	<h4>Acts on <?php echo htmlspecialchars($_v['data_panel']['day_label'], ENT_QUOTES);?>
</h4>
	<ol class="dash-acts">
<?php if(!empty($_v['data_panel']['acts']))foreach($_v['data_panel']['acts'] as $_v['act']){?>		<li data-run-id="<?php echo htmlspecialchars($_v['act']['id'], ENT_QUOTES);?>
"><time><?php echo htmlspecialchars($_v['act']['time'], ENT_QUOTES);?>
</time> <?php if($_v['act']['href']){?>
<a href="<?php echo htmlspecialchars($_v['act']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['act']['task'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['act']['task'], ENT_QUOTES); }?> <span class="badge"><?php echo htmlspecialchars($_v['act']['state'], ENT_QUOTES);?>
</span> <span class="faint"><?php echo htmlspecialchars($_v['act']['place'], ENT_QUOTES);?>
</span></li>
<?php }else{?>
		<li class="faint">No acts in this day.</li>
<?php }?>	</ol>
<?php }?>
</div>

		</div>
	</details>
</div>
