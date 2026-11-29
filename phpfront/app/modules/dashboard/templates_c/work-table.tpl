<?php $_v=&$this->vars;?>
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
