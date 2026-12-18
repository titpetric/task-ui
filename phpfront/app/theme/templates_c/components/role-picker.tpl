<?php $_v=&$this->vars;?>
<div class="field">
	<label for="<?php echo htmlspecialchars($_v['data_role']['id'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_role']['label'], ENT_QUOTES);?>
</label>
	<select id="<?php echo htmlspecialchars($_v['data_role']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_role']['name'], ENT_QUOTES);?>
"<?php if($_v['data_role']['disabled']){?>
 disabled<?php }?>>
<?php if(!empty($_v['data_role']['options']))foreach($_v['data_role']['options'] as $_v['option']){?>		<option value="<?php echo htmlspecialchars($_v['option']['value'], ENT_QUOTES);?>
"<?php if($_v['option']['selected']){?>
 selected<?php }?>><?php echo htmlspecialchars($_v['option']['label'], ENT_QUOTES);?>
</option>
<?php }?>	</select>
<?php if($_v['data_role']['help']){?>
	<small class="faint"><?php echo htmlspecialchars($_v['data_role']['help'], ENT_QUOTES);?>
</small>
<?php }?></div>
