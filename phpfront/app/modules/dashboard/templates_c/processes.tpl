<?php $_v=&$this->vars;?>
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
