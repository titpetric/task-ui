<?php $_v=&$this->vars; if($_v['data_action']['children']){?>
<details class="pipeline-group">
	<summary class="pipeline-item group"><?php echo htmlspecialchars($_v['data_action']['label'], ENT_QUOTES);?>
</summary>
	<div class="pipeline-group-menu">
<?php if(!empty($_v['data_action']['children']))foreach($_v['data_action']['children'] as $_v['action']){?>		<a class="<?php echo htmlspecialchars($_v['action']['class'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['action']['href'], ENT_QUOTES);?>
" role="menuitem"><?php echo htmlspecialchars($_v['action']['label'], ENT_QUOTES);?>
</a>
<?php }?>	</div>
</details>
<?php }else{?>
<a class="<?php echo htmlspecialchars($_v['data_action']['class'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['data_action']['href'], ENT_QUOTES);?>
" role="menuitem"><?php echo htmlspecialchars($_v['data_action']['label'], ENT_QUOTES);?>
</a>
<?php }?>