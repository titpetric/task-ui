<?php $_v=&$this->vars;?>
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
