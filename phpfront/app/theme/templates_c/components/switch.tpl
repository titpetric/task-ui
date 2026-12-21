<?php $_v=&$this->vars;?>
	<div class="field">
		<label class="switch-row" for="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
">
			<span class="switch">
				<input type="checkbox" id="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_switch']['name'], ENT_QUOTES);?>
" value="1" data-type="toggle"<?php if($_v['data_switch']['checked']){?>
 checked<?php }?><?php if($_v['data_switch']['disabled']){?>
 disabled<?php }?>>
				<i aria-hidden="true"></i>
			</span>
			<span><?php echo htmlspecialchars($_v['data_switch']['label'], ENT_QUOTES);?>
</span>
		</label>
	</div>
