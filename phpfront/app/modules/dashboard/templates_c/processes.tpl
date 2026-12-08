<?php $_v=&$this->vars;?>
<section class="block dash-processes">
	<div class="block-head">
		<h3>Processes</h3>
		<span class="dash-stats"><b><?php echo htmlspecialchars($_v['data_processes']['count'], ENT_QUOTES);?>
</b> in flight<?php if($_v['data_processes']['killed']){?>
 · <b class="bad"><?php echo htmlspecialchars($_v['data_processes']['killed'], ENT_QUOTES);?>
</b> ended<?php }?></span>
	</div>
<?php if($_v['data_processes']['rows']){?>
	<div class="table-wrap">
	<table class="table processes">
		<thead><tr><th>Process</th><th>Workspace</th><th>Who</th><th>State</th><th>PID</th><th>Active / memory</th><th class="actions">Actions</th></tr></thead>
		<tbody>
<?php if(!empty($_v['data_processes']['rows']))foreach($_v['data_processes']['rows'] as $_v['proc']){?>			<tr>
				<td class="key"><a href="<?php echo htmlspecialchars($_v['proc']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['proc']['title'], ENT_QUOTES);?>
</a></td>
				<td><?php if($_v['proc']['workspaceHref']){?>
<a href="<?php echo htmlspecialchars($_v['proc']['workspaceHref'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['proc']['workspace'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['proc']['workspace'], ENT_QUOTES); }?></td>
				<td><span class="who-ran"><?php $_v['data_user'] = $_v['proc']['who']['user'];?>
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
</span></td>
				<td><span class="badge <?php echo htmlspecialchars($_v['proc']['tone'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['proc']['state'], ENT_QUOTES);?>
</span></td>
				<td class="mono"><?php echo htmlspecialchars($_v['proc']['pid'], ENT_QUOTES);?>
</td>
				<td class="nowrap"><?php echo htmlspecialchars($_v['proc']['detail'], ENT_QUOTES); if($_v['proc']['memory']){?>
 · <?php echo htmlspecialchars($_v['proc']['memory'], ENT_QUOTES); }?></td>
				<td class="actions">
					<a class="btn btn-xs" href="<?php echo htmlspecialchars($_v['proc']['href'], ENT_QUOTES);?>
"<?php if($_v['proc']['kind'] === "run"){?>
 data-attach="<?php echo htmlspecialchars($_v['proc']['id'], ENT_QUOTES);?>
"<?php }?>>Attach</a>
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
<?php }?>				</td>
			</tr>
<?php }?>		</tbody>
	</table>
	</div>
<?php }else{?>
	<p class="faint">Nothing is running.</p>
<?php }?>
</section>
