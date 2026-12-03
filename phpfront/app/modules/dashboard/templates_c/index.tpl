<?php $_v=&$this->vars; $_v['data_head'] = $_v['data']['head'];?>

<div class="page-head">
	<div>
		<h2><?php if($_v['data_head']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['data_head']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <?php }?><?php echo htmlspecialchars($_v['data_head']['title'], ENT_QUOTES); if($_v['data_head']['badge']){?>
 <span class="badge<?php if($_v['data_head']['tone']){?>
 <?php echo htmlspecialchars($_v['data_head']['tone'], ENT_QUOTES); }?>"><?php echo htmlspecialchars($_v['data_head']['badge'], ENT_QUOTES);?>
</span><?php }?><?php if(!empty($_v['data_head']['tags']))foreach($_v['data_head']['tags'] as $_v['tag']){?> <span class="badge"><?php echo htmlspecialchars($_v['tag'], ENT_QUOTES);?>
</span><?php }?><?php if($_v['data_head']['note']){?>
 <span class="term-title" title="<?php echo htmlspecialchars($_v['data_head']['note'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_head']['note'], ENT_QUOTES);?>
</span><?php }?></h2>
<?php if($_v['data_head']['lead'] || $_v['data_head']['leads']){?>
		<p><?php echo $_v['data_head']['lead'];?>
</p>
<?php }?><?php if($_v['data_head']['faint']){?>
		<p class="faint"><?php echo htmlspecialchars($_v['data_head']['faint'], ENT_QUOTES);?>
</p>
<?php }?>	</div>
<?php if($_v['data_head']['show']){?>
	<div class="actions"<?php if($_v['data_head']['live']){?>
 data-actions<?php }?>>
<?php if($_v['data_head']['run']){?>
		<?php $_v['data_run'] = $_v['data_head']['run'];?>
<div class="run-split">
	<button type="button" class="btn btn-primary btn-sm" data-run data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['what'], ENT_QUOTES);?>
"<?php if($_v['data_run']['args']){?>
 data-args="<?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
" title="Run with arguments after <?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
"<?php }?>><i class="ic ic-play" aria-hidden="true"></i>Run<?php if($_v['data_run']['takesArgs']){?>
...<?php }?></button>
<?php if($_v['data_run']['menu']){?>
	<details class="more-menu run-menu">
		<summary class="btn btn-primary btn-sm run-caret" aria-haspopup="menu" aria-expanded="false" title="More ways to run <?php echo htmlspecialchars($_v['data_run']['name'], ENT_QUOTES);?>
" aria-label="More ways to run <?php echo htmlspecialchars($_v['data_run']['name'], ENT_QUOTES);?>
"><i class="ic ic-down" aria-hidden="true"></i></summary>
		<div class="more-list">
			<div class="more-items" role="menu" aria-label="Run options">
<?php if($_v['data_run']['summarize']){?>
				<button type="button" class="more-item" role="menuitem" data-run data-summarize data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['what'], ENT_QUOTES);?>
"<?php if($_v['data_run']['args']){?>
 data-args="<?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
"<?php }?> title="Run and summarize"><i class="ic ic-summary" aria-hidden="true"></i><span>Run and summarize</span></button>
<?php }?><?php if($_v['data_run']['force']){?>
				<button type="button" class="more-item danger" role="menuitem" data-run data-force data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['place'], ENT_QUOTES);?>
" title="Run out of hours, with a reason"><i class="ic ic-play" aria-hidden="true"></i><span>Run force</span></button>
<?php }?>			</div>
		</div>
	</details>
<?php }?></div>

<?php }?><?php if($_v['data_head']['buttons']['items']){?>
		<?php $_v['data_buttons'] = $_v['data_head']['buttons']; if(!empty($_v['data_buttons']['items']))foreach($_v['data_buttons']['items'] as $_v['button']){?><?php if($_v['button']['bare']){?>
	<button type="button" class="btn-icon"<?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i></button>
<?php }elseif($_v['button']['faint']){?>
	<span class="faint run-denied"><?php echo htmlspecialchars($_v['button']['faint'], ENT_QUOTES);?>
</span>
<?php }elseif($_v['button']['href']){?>
	<a class="<?php echo htmlspecialchars($_v['button']['className'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['button']['href'], ENT_QUOTES);?>
"<?php if($_v['button']['download']){?>
 download<?php }?><?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><?php if($_v['button']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['button']['label'], ENT_QUOTES);?>
</a>
<?php }else{?>
	<button type="button" class="<?php echo htmlspecialchars($_v['button']['className'], ENT_QUOTES);?>
"<?php if($_v['button']['disabled']){?>
 disabled<?php if($_v['button']['note']){?>
 title="<?php echo htmlspecialchars($_v['button']['note'], ENT_QUOTES);?>
"<?php }?><?php }?><?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><?php if($_v['button']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['button']['label'], ENT_QUOTES);?>
</button>
<?php }?><?php }}?><?php if($_v['data_head']['actions']){?>
		<?php $_v['data_menu'] = $_v['data_head']['actions'];?>

		<?php if(!$_v['data_menu']['empty']){?>
<details class="more-menu">
	<summary class="btn-icon" aria-haspopup="menu" aria-expanded="false" title="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
"><i class="ic ic-more" aria-hidden="true"></i></summary>
	<div class="more-list">
<?php if($_v['data_menu']['details']){?>
		<dl class="more-details">
<?php if(!empty($_v['data_menu']['details']))foreach($_v['data_menu']['details'] as $_v['detail']){?>			<dt><?php echo htmlspecialchars($_v['detail']['label'], ENT_QUOTES);?>
</dt><dd<?php if($_v['detail']['mono']){?>
 class="mono"<?php }?><?php if($_v['detail']['title']){?>
 title="<?php echo htmlspecialchars($_v['detail']['title'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['detail']['value'], ENT_QUOTES);?>
</dd>
<?php }?>		</dl>
<?php }?>		<div class="more-items" role="menu" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
">
<?php if(!empty($_v['data_menu']['groups']))foreach($_v['data_menu']['groups'] as $_v['index'] => $_v['group']){?><?php if($_v['index']){?>
			<hr class="more-sep">
<?php }?><?php if(!empty($_v['group']))foreach($_v['group'] as $_v['item']){?><?php if($_v['item']['href']){?>
			<a class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem" href="<?php echo htmlspecialchars($_v['item']['href'], ENT_QUOTES);?>
"<?php if($_v['item']['download']){?>
 download<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></a>
<?php }else{?>
			<button type="button" class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem"<?php if($_v['item']['disabled']){?>
 disabled<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></button>
<?php }?><?php }?><?php }?>
		</div>
	</div>
</details><?php }}?>	</div>
<?php }?></div>

<?php if($_v['data']['note']){?>
<div class="alert bad" role="alert"><b><?php echo htmlspecialchars($_v['data']['note']['pipelines'], ENT_QUOTES);?>
 <?php echo htmlspecialchars($_v['data']['note']['says'], ENT_QUOTES);?>
 errors</b> in <?php if(!empty($_v['data']['note']['workspaces']))foreach($_v['data']['note']['workspaces'] as $_v['i'] => $_v['ws']){?><?php if($_v['i']){?>
, <?php }?><a href="<?php echo htmlspecialchars($_v['ws']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['ws']['name'], ENT_QUOTES);?>
</a><?php }?>. <?php echo htmlspecialchars($_v['data']['note']['lists'], ENT_QUOTES);?>
 them.</div>
<?php }?>
<div data-processes-block><?php $_v['data_processes'] = $_v['data']['processes'];?>
<section class="block dash-processes">
	<div class="block-head">
		<h3>Claude processes</h3>
		<span class="dash-stats"><b><?php echo htmlspecialchars($_v['data_processes']['count'], ENT_QUOTES);?>
</b> live</span>
	</div>
<?php if($_v['data_processes']['rows']){?>
	<div class="table-wrap">
	<table class="table">
		<thead><tr><th>Thread</th><th>Who</th><th>State</th><th>PID</th><th>Memory</th></tr></thead>
		<tbody>
<?php if(!empty($_v['data_processes']['rows']))foreach($_v['data_processes']['rows'] as $_v['proc']){?>			<tr>
				<td class="key"><a href="<?php echo htmlspecialchars($_v['proc']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['proc']['question'], ENT_QUOTES);?>
</a></td>
				<td><?php echo htmlspecialchars($_v['proc']['user'], ENT_QUOTES);?>
</td>
				<td><span class="badge <?php echo htmlspecialchars($_v['proc']['tone'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['proc']['state'], ENT_QUOTES);?>
</span></td>
				<td class="mono"><?php echo htmlspecialchars($_v['proc']['pid'], ENT_QUOTES);?>
</td>
				<td class="nowrap"><?php echo htmlspecialchars($_v['proc']['memory'], ENT_QUOTES);?>
</td>
			</tr>
<?php }?>		</tbody>
	</table>
	</div>
<?php }else{?>
	<p class="faint">No Claude process is up. One starts with a thread's first turn and stops after ten idle minutes.</p>
<?php }?>
</section>
</div>
<nav class="dash-tabs" aria-label="Dashboard views">
<?php if(!empty($_v['data']['tabs']))foreach($_v['data']['tabs'] as $_v['tab']){?>	<a class="dash-tab<?php if($_v['tab']['active']){?>
 active<?php }?>" href="<?php echo htmlspecialchars($_v['tab']['href'], ENT_QUOTES);?>
"<?php if($_v['tab']['active']){?>
 aria-current="page"<?php }?>><i class="ic ic-<?php echo htmlspecialchars($_v['tab']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <?php echo htmlspecialchars($_v['tab']['label'], ENT_QUOTES);?>
</a>
<?php }?></nav>
<?php if($_v['data']['tab'] === "users"){if(!empty($_v['data']['users']))foreach($_v['data']['users'] as $_v['user']){?>
<section class="dash-group">
	<div class="block-head">
		<h3><?php $_v['data_user'] = $_v['user']['who'];?>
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
		<span class="dash-stats" title="<?php echo htmlspecialchars($_v['user']['stats']['title'], ENT_QUOTES);?>
">24h <b><?php echo htmlspecialchars($_v['user']['stats']['day'], ENT_QUOTES);?>
</b><?php if($_v['user']['stats']['day_bad']){?>
<span class="bad">/<?php echo htmlspecialchars($_v['user']['stats']['day_bad'], ENT_QUOTES);?>
</span><?php }?> <span class="dash-sep">|</span> 7d <b><?php echo htmlspecialchars($_v['user']['stats']['week'], ENT_QUOTES);?>
</b><?php if($_v['user']['stats']['week_bad']){?>
<span class="bad">/<?php echo htmlspecialchars($_v['user']['stats']['week_bad'], ENT_QUOTES);?>
</span><?php }?></span>
	</div>
<?php $_v['data_rows'] = $_v['user']['runs'];?>
<div class="table-wrap">
<table class="table">
	<thead><tr><th>Started</th><th>Task</th><th>Place</th><th>By</th><th>Took</th><th>Result</th></tr></thead>
	<tbody>
<?php if(!empty($_v['data_rows']))foreach($_v['data_rows'] as $_v['row']){?>		<tr data-run-id="<?php echo htmlspecialchars($_v['row']['id'], ENT_QUOTES);?>
">
			<td class="nowrap" title="<?php echo htmlspecialchars($_v['row']['stamp'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['ago'], ENT_QUOTES);?>
</td>
			<td class="key" title="<?php echo htmlspecialchars($_v['row']['command'], ENT_QUOTES);?>
"><?php if($_v['row']['href']){?>
<a href="<?php echo htmlspecialchars($_v['row']['href'], ENT_QUOTES);?>
"><?php if($_v['row']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['row']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <?php }?><?php echo htmlspecialchars($_v['row']['task'], ENT_QUOTES);?>
</a><?php }else{ if($_v['row']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['row']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <?php }?><?php echo htmlspecialchars($_v['row']['task'], ENT_QUOTES); }?></td>
			<td><?php if($_v['row']['place_href']){?>
<a href="<?php echo htmlspecialchars($_v['row']['place_href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['place'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['row']['place'], ENT_QUOTES); }?></td>
			<td><?php $_v['data_user'] = $_v['row']['who']['user'];?>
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
			<td class="nowrap"><?php echo htmlspecialchars($_v['row']['took'], ENT_QUOTES);?>
</td>
			<td><?php $_v['data_state'] = $_v['row']['state']; if($_v['data_state']['id']){?>
<span class="state" data-run-id="<?php echo htmlspecialchars($_v['data_state']['id'], ENT_QUOTES);?>
"<?php if($_v['data_state']['ended']){?>
 data-finished="true"<?php }?>><i class="dot <?php echo htmlspecialchars($_v['data_state']['state'], ENT_QUOTES);?>
"></i><?php echo htmlspecialchars($_v['data_state']['state'], ENT_QUOTES); if($_v['data_state']['code'] !== ""){?>
 <span class="faint">(<?php echo htmlspecialchars($_v['data_state']['code'], ENT_QUOTES);?>
)</span><?php }?></span><?php }else{?>
<span class="faint">never run</span><?php }?>
</td>
		</tr>
<?php }else{?>
		<tr class="empty"><td colspan="6">No runs.</td></tr>
<?php }?>	</tbody>
</table>
</div>

</section>
<?php } }else{if(!empty($_v['data']['workspaces']))foreach($_v['data']['workspaces'] as $_v['ws']){?>
<section class="dash-group">
	<div class="block-head">
		<h3><i class="ic ic-<?php echo htmlspecialchars($_v['ws']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <a href="<?php echo htmlspecialchars($_v['ws']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['ws']['title'], ENT_QUOTES);?>
</a></h3>
		<span class="dash-stats" title="<?php echo htmlspecialchars($_v['ws']['stats']['title'], ENT_QUOTES);?>
">24h <b><?php echo htmlspecialchars($_v['ws']['stats']['day'], ENT_QUOTES);?>
</b><?php if($_v['ws']['stats']['day_bad']){?>
<span class="bad">/<?php echo htmlspecialchars($_v['ws']['stats']['day_bad'], ENT_QUOTES);?>
</span><?php }?> <span class="dash-sep">|</span> 7d <b><?php echo htmlspecialchars($_v['ws']['stats']['week'], ENT_QUOTES);?>
</b><?php if($_v['ws']['stats']['week_bad']){?>
<span class="bad">/<?php echo htmlspecialchars($_v['ws']['stats']['week_bad'], ENT_QUOTES);?>
</span><?php }?></span>
	</div>
<?php $_v['data_rows'] = $_v['ws']['runs'];?>
<div class="table-wrap">
<table class="table">
	<thead><tr><th>Started</th><th>Task</th><th>Place</th><th>By</th><th>Took</th><th>Result</th></tr></thead>
	<tbody>
<?php if(!empty($_v['data_rows']))foreach($_v['data_rows'] as $_v['row']){?>		<tr data-run-id="<?php echo htmlspecialchars($_v['row']['id'], ENT_QUOTES);?>
">
			<td class="nowrap" title="<?php echo htmlspecialchars($_v['row']['stamp'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['ago'], ENT_QUOTES);?>
</td>
			<td class="key" title="<?php echo htmlspecialchars($_v['row']['command'], ENT_QUOTES);?>
"><?php if($_v['row']['href']){?>
<a href="<?php echo htmlspecialchars($_v['row']['href'], ENT_QUOTES);?>
"><?php if($_v['row']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['row']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <?php }?><?php echo htmlspecialchars($_v['row']['task'], ENT_QUOTES);?>
</a><?php }else{ if($_v['row']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['row']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <?php }?><?php echo htmlspecialchars($_v['row']['task'], ENT_QUOTES); }?></td>
			<td><?php if($_v['row']['place_href']){?>
<a href="<?php echo htmlspecialchars($_v['row']['place_href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['place'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['row']['place'], ENT_QUOTES); }?></td>
			<td><?php $_v['data_user'] = $_v['row']['who']['user'];?>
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
			<td class="nowrap"><?php echo htmlspecialchars($_v['row']['took'], ENT_QUOTES);?>
</td>
			<td><?php $_v['data_state'] = $_v['row']['state']; if($_v['data_state']['id']){?>
<span class="state" data-run-id="<?php echo htmlspecialchars($_v['data_state']['id'], ENT_QUOTES);?>
"<?php if($_v['data_state']['ended']){?>
 data-finished="true"<?php }?>><i class="dot <?php echo htmlspecialchars($_v['data_state']['state'], ENT_QUOTES);?>
"></i><?php echo htmlspecialchars($_v['data_state']['state'], ENT_QUOTES); if($_v['data_state']['code'] !== ""){?>
 <span class="faint">(<?php echo htmlspecialchars($_v['data_state']['code'], ENT_QUOTES);?>
)</span><?php }?></span><?php }else{?>
<span class="faint">never run</span><?php }?>
</td>
		</tr>
<?php }else{?>
		<tr class="empty"><td colspan="6">No runs.</td></tr>
<?php }?>	</tbody>
</table>
</div>

</section>
<?php } }?>
