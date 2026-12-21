<?php $_v=&$this->vars;?>
<form method="get" action="<?php echo htmlspecialchars($_v['data_filters']['action'], ENT_QUOTES);?>
" class="<?php echo htmlspecialchars($_v['data_filters']['class'], ENT_QUOTES);?>
"<?php if($_v['data_filters']['htmx']){?>
 hx-get="<?php echo htmlspecialchars($_v['data_filters']['action'], ENT_QUOTES);?>
" hx-target="#runs-view" hx-select="#runs-view" hx-swap="outerHTML" hx-push-url="true"<?php }?>>
<?php if(!empty($_v['data_filters']['fields']))foreach($_v['data_filters']['fields'] as $_v['field']){?><?php if($_v['field']['type'] === "search"){?>
	<input class="<?php echo htmlspecialchars($_v['field']['class'], ENT_QUOTES);?>
" type="search" name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['field']['value'], ENT_QUOTES);?>
" placeholder="<?php echo htmlspecialchars($_v['field']['placeholder'], ENT_QUOTES);?>
" aria-label="<?php echo htmlspecialchars($_v['field']['aria'], ENT_QUOTES);?>
"<?php if($_v['field']['shortcut']){?>
 aria-keyshortcuts="<?php echo htmlspecialchars($_v['field']['shortcut'], ENT_QUOTES);?>
"<?php }?><?php if($_v['field']['title']){?>
 title="<?php echo htmlspecialchars($_v['field']['title'], ENT_QUOTES);?>
"<?php }?> spellcheck="false" autocomplete="off">
<?php }elseif($_v['field']['type'] === "select"){?>
	<label<?php if($_v['field']['labelClass']){?>
 class="<?php echo htmlspecialchars($_v['field']['labelClass'], ENT_QUOTES);?>
"<?php }?><?php if($_v['field']['id']){?>
 for="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['field']['label'], ENT_QUOTES);?>

		<select<?php if($_v['field']['id']){?>
 id="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?> name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
">
<?php if($_v['field']['empty']){?>
			<option value=""><?php echo htmlspecialchars($_v['field']['empty'], ENT_QUOTES);?>
</option>
<?php }?><?php if(!empty($_v['field']['options']))foreach($_v['field']['options'] as $_v['option']){?>			<option value="<?php echo htmlspecialchars($_v['option']['value'], ENT_QUOTES);?>
"<?php if($_v['option']['selected']){?>
 selected<?php }?>><?php echo htmlspecialchars($_v['option']['label'], ENT_QUOTES);?>
</option>
<?php }?>		</select>
	</label>
<?php }else{?>
	<label<?php if($_v['field']['labelClass']){?>
 class="<?php echo htmlspecialchars($_v['field']['labelClass'], ENT_QUOTES);?>
"<?php }?><?php if($_v['field']['id']){?>
 for="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['field']['label'], ENT_QUOTES);?>
 <input<?php if($_v['field']['id']){?>
 id="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?> type="text" name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['field']['value'], ENT_QUOTES);?>
"<?php if($_v['field']['list']){?>
 list="<?php echo htmlspecialchars($_v['field']['list'], ENT_QUOTES);?>
"<?php }?><?php if($_v['field']['placeholder']){?>
 placeholder="<?php echo htmlspecialchars($_v['field']['placeholder'], ENT_QUOTES);?>
"<?php }?> spellcheck="false" autocomplete="off"></label>
<?php }?><?php }?><?php if($_v['data_filters']['details']){?>
	<details class="<?php echo htmlspecialchars($_v['data_filters']['moreClass'], ENT_QUOTES);?>
"<?php if($_v['data_filters']['open']){?>
 open<?php }?>>
		<summary class="faint"><?php echo htmlspecialchars($_v['data_filters']['detailsLabel'], ENT_QUOTES); if($_v['data_filters']['detailed']){?>
 <span class="badge signal">on</span><?php }?></summary>
		<div class="<?php echo htmlspecialchars($_v['data_filters']['fieldsClass'], ENT_QUOTES);?>
">
<?php if(!empty($_v['data_filters']['advanced']))foreach($_v['data_filters']['advanced'] as $_v['field']){?><?php if($_v['field']['type'] === "select"){?>
			<label<?php if($_v['field']['id']){?>
 for="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['field']['label'], ENT_QUOTES);?>

				<select<?php if($_v['field']['id']){?>
 id="<?php echo htmlspecialchars($_v['field']['id'], ENT_QUOTES);?>
"<?php }?> name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
">
<?php if($_v['field']['empty']){?>
					<option value=""><?php echo htmlspecialchars($_v['field']['empty'], ENT_QUOTES);?>
</option>
<?php }?><?php if(!empty($_v['field']['options']))foreach($_v['field']['options'] as $_v['option']){?>					<option value="<?php echo htmlspecialchars($_v['option']['value'], ENT_QUOTES);?>
"<?php if($_v['option']['selected']){?>
 selected<?php }?>><?php echo htmlspecialchars($_v['option']['label'], ENT_QUOTES);?>
</option>
<?php }?>				</select>
			</label>
<?php }else{?>
			<label><?php echo htmlspecialchars($_v['field']['label'], ENT_QUOTES);?>
 <input type="text" name="<?php echo htmlspecialchars($_v['field']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['field']['value'], ENT_QUOTES);?>
"<?php if($_v['field']['list']){?>
 list="<?php echo htmlspecialchars($_v['field']['list'], ENT_QUOTES);?>
"<?php }?> spellcheck="false" autocomplete="off"></label>
<?php }?><?php }?>			<div class="<?php echo htmlspecialchars($_v['data_filters']['actionsClass'], ENT_QUOTES);?>
">
				<button class="btn btn-sm" type="submit"><?php echo htmlspecialchars($_v['data_filters']['submit'], ENT_QUOTES);?>
</button>
<?php if($_v['data_filters']['clear']){?>
				<a class="btn btn-sm" href="<?php echo htmlspecialchars($_v['data_filters']['clear'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_filters']['clearLabel'], ENT_QUOTES);?>
</a>
<?php }?>			</div>
		</div>
	</details>
<?php }else{ if(!empty($_v['data_filters']['hidden']))foreach($_v['data_filters']['hidden'] as $_v['hidden']){?>	<input type="hidden" name="<?php echo htmlspecialchars($_v['hidden']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['hidden']['value'], ENT_QUOTES);?>
">
<?php }?>	<button class="btn" type="submit"><?php echo htmlspecialchars($_v['data_filters']['submit'], ENT_QUOTES);?>
</button>
<?php if($_v['data_filters']['clear']){?>
	<a class="btn" href="<?php echo htmlspecialchars($_v['data_filters']['clear'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_filters']['clearLabel'], ENT_QUOTES);?>
</a>
<?php }?><?php }?><?php if(!empty($_v['data_filters']['datalist']))foreach($_v['data_filters']['datalist'] as $_v['list']){?>	<datalist id="<?php echo htmlspecialchars($_v['list']['id'], ENT_QUOTES);?>
">
<?php if(!empty($_v['list']['values']))foreach($_v['list']['values'] as $_v['value']){?>		<option value="<?php echo htmlspecialchars($_v['value'], ENT_QUOTES);?>
"></option>
<?php }?>	</datalist>
<?php }?></form>
