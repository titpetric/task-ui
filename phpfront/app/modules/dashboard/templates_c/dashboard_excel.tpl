<?php $_v=&$this->vars;?>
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
