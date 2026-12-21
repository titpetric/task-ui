<?php $_v=&$this->vars; if($_v['data_field']['kind'] === "secret"){?>
							<div class="field wf-wide">
								<label for="<?php echo htmlspecialchars($_v['data_field']['id'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_field']['label'], ENT_QUOTES); if($_v['data_field']['badge']){?>
 <span class="badge<?php if($_v['data_field']['tone']){?>
 <?php echo htmlspecialchars($_v['data_field']['tone'], ENT_QUOTES); }?>"><?php echo htmlspecialchars($_v['data_field']['badge'], ENT_QUOTES);?>
</span><?php }?></label>
								<input type="password" id="<?php echo htmlspecialchars($_v['data_field']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_field']['name'], ENT_QUOTES);?>
" placeholder="<?php echo htmlspecialchars($_v['data_field']['placeholder'], ENT_QUOTES);?>
" autocomplete="new-password" spellcheck="false">
								<small class="faint"><?php echo htmlspecialchars($_v['data_field']['help'], ENT_QUOTES);?>
</small>
							</div>
<?php }else{?>
							<div class="field">
								<label for="<?php echo htmlspecialchars($_v['data_field']['id'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_field']['label'], ENT_QUOTES);?>
</label>
<?php if($_v['data_field']['kind'] === "select"){?>
								<select id="<?php echo htmlspecialchars($_v['data_field']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_field']['name'], ENT_QUOTES);?>
">
<?php if(!empty($_v['data_field']['options']))foreach($_v['data_field']['options'] as $_v['option']){?>									<option value="<?php echo htmlspecialchars($_v['option']['value'], ENT_QUOTES);?>
"<?php if($_v['option']['selected']){?>
 selected<?php }?>><?php echo htmlspecialchars($_v['option']['value'], ENT_QUOTES);?>
</option>
<?php }?>								</select>
<?php }else{?>
								<input type="text" id="<?php echo htmlspecialchars($_v['data_field']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_field']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['data_field']['value'], ENT_QUOTES);?>
" placeholder="<?php echo htmlspecialchars($_v['data_field']['placeholder'], ENT_QUOTES);?>
" autocomplete="off" spellcheck="false">
<?php }?>								<small class="faint"><?php echo htmlspecialchars($_v['data_field']['help'], ENT_QUOTES);?>
</small>
							</div>
<?php }?>