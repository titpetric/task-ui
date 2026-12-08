<?php $_v=&$this->vars;?>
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
