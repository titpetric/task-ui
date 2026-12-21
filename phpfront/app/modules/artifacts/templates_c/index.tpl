<?php $_v=&$this->vars; $_v['data_head'] = $_v['data']['head'];?>

<div class="page-head">
	<div>
		<h2><?php if($_v['data_head']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['data_head']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <?php }?><?php echo htmlspecialchars($_v['data_head']['title'], ENT_QUOTES); if($_v['data_head']['badge']){?>
 <span class="badge<?php if($_v['data_head']['tone']){?>
 <?php echo htmlspecialchars($_v['data_head']['tone'], ENT_QUOTES); }?>"><?php echo htmlspecialchars($_v['data_head']['badge'], ENT_QUOTES);?>
</span><?php }?><?php if(!empty($_v['data_head']['tags']))foreach($_v['data_head']['tags'] as $_v['tag']){?> <span class="badge"><?php echo htmlspecialchars($_v['tag'], ENT_QUOTES);?>
</span><?php }?><?php if($_v['data_head']['note']){?>
 <span class="term-title" title="<?php echo htmlspecialchars($_v['data_head']['note'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_head']['note'], ENT_QUOTES);?>
</span><?php }?></h2>
<?php if($_v['data_head']['lead'] || $_v['data_head']['leads']){?>
		<p><?php echo $_v['data_head']['lead'];?>
</p>
<?php }?><?php if($_v['data_head']['faint']){?>
		<p class="faint"><?php echo htmlspecialchars($_v['data_head']['faint'], ENT_QUOTES);?>
</p>
<?php }?>	</div>
<?php if($_v['data_head']['show']){?>
	<div class="actions"<?php if($_v['data_head']['live']){?>
 data-actions<?php }?>>
<?php if($_v['data_head']['run']){?>
		<?php $_v['data_run'] = $_v['data_head']['run'];?>
<div class="run-split">
	<button type="button" class="btn btn-primary btn-sm" data-run data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['what'], ENT_QUOTES);?>
"<?php if($_v['data_run']['args']){?>
 data-args="<?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
" title="Run with arguments after <?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
"<?php }?>><i class="ic ic-play" aria-hidden="true"></i>Run<?php if($_v['data_run']['takesArgs']){?>
...<?php }?></button>
<?php if($_v['data_run']['menu']){?>
	<details class="more-menu run-menu">
		<summary class="btn btn-primary btn-sm run-caret" aria-haspopup="menu" aria-expanded="false" title="More ways to run <?php echo htmlspecialchars($_v['data_run']['name'], ENT_QUOTES);?>
" aria-label="More ways to run <?php echo htmlspecialchars($_v['data_run']['name'], ENT_QUOTES);?>
"><i class="ic ic-down" aria-hidden="true"></i></summary>
		<div class="more-list">
			<div class="more-items" role="menu" aria-label="Run options">
<?php if($_v['data_run']['summarize']){?>
				<button type="button" class="more-item" role="menuitem" data-run data-summarize data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['what'], ENT_QUOTES);?>
"<?php if($_v['data_run']['args']){?>
 data-args="<?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
"<?php }?> title="Run and summarize"><i class="ic ic-summary" aria-hidden="true"></i><span>Run and summarize</span></button>
<?php }?><?php if($_v['data_run']['force']){?>
				<button type="button" class="more-item danger" role="menuitem" data-run data-force data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['place'], ENT_QUOTES);?>
" title="Run out of hours, with a reason"><i class="ic ic-play" aria-hidden="true"></i><span>Run force</span></button>
<?php }?>			</div>
		</div>
	</details>
<?php }?></div>

<?php }?><?php if($_v['data_head']['buttons']['items']){?>
		<?php $_v['data_buttons'] = $_v['data_head']['buttons']; if(!empty($_v['data_buttons']['items']))foreach($_v['data_buttons']['items'] as $_v['button']){?><?php if($_v['button']['bare']){?>
	<button type="button" class="btn-icon"<?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i></button>
<?php }elseif($_v['button']['faint']){?>
	<span class="faint run-denied"><?php echo htmlspecialchars($_v['button']['faint'], ENT_QUOTES);?>
</span>
<?php }elseif($_v['button']['href']){?>
	<a class="<?php echo htmlspecialchars($_v['button']['className'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['button']['href'], ENT_QUOTES);?>
"<?php if($_v['button']['download']){?>
 download<?php }?><?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><?php if($_v['button']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['button']['label'], ENT_QUOTES);?>
</a>
<?php }else{?>
	<button type="button" class="<?php echo htmlspecialchars($_v['button']['className'], ENT_QUOTES);?>
"<?php if($_v['button']['disabled']){?>
 disabled<?php if($_v['button']['note']){?>
 title="<?php echo htmlspecialchars($_v['button']['note'], ENT_QUOTES);?>
"<?php }?><?php }?><?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><?php if($_v['button']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['button']['label'], ENT_QUOTES);?>
</button>
<?php }?><?php }}?><?php if($_v['data_head']['actions']){?>
		<?php $_v['data_menu'] = $_v['data_head']['actions'];?>

		<?php if(!$_v['data_menu']['empty']){?>
<details class="more-menu">
	<summary class="btn-icon" aria-haspopup="menu" aria-expanded="false" title="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
"><i class="ic ic-more" aria-hidden="true"></i></summary>
	<div class="more-list">
<?php if($_v['data_menu']['details']){?>
		<dl class="more-details">
<?php if(!empty($_v['data_menu']['details']))foreach($_v['data_menu']['details'] as $_v['detail']){?>			<dt><?php echo htmlspecialchars($_v['detail']['label'], ENT_QUOTES);?>
</dt><dd<?php if($_v['detail']['mono']){?>
 class="mono"<?php }?><?php if($_v['detail']['title']){?>
 title="<?php echo htmlspecialchars($_v['detail']['title'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['detail']['value'], ENT_QUOTES);?>
</dd>
<?php }?>		</dl>
<?php }?>		<div class="more-items" role="menu" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
">
<?php if(!empty($_v['data_menu']['groups']))foreach($_v['data_menu']['groups'] as $_v['index'] => $_v['group']){?><?php if($_v['index']){?>
			<hr class="more-sep">
<?php }?><?php if(!empty($_v['group']))foreach($_v['group'] as $_v['item']){?><?php if($_v['item']['href']){?>
			<a class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem" href="<?php echo htmlspecialchars($_v['item']['href'], ENT_QUOTES);?>
"<?php if($_v['item']['download']){?>
 download<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></a>
<?php }else{?>
			<button type="button" class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem"<?php if($_v['item']['disabled']){?>
 disabled<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></button>
<?php }?><?php }?><?php }?>
		</div>
	</div>
</details><?php }}?>	</div>
<?php }?></div>


<?php if($_v['data']['space']){?>
<section class="block">
	<h3>Space</h3>
<?php $_v['data_space'] = $_v['data']['space'];?>

<div class="spacebar" role="img" aria-label="<?php echo htmlspecialchars($_v['data_space']['total'], ENT_QUOTES);?>
 in all: <?php echo htmlspecialchars($_v['data_space']['files'], ENT_QUOTES);?>
 of files, <?php echo htmlspecialchars($_v['data_space']['history'], ENT_QUOTES);?>
 of history">
	<div class="spacebar-track"><i class="files" style="width: <?php echo htmlspecialchars($_v['data_space']['filesPercent'], ENT_QUOTES);?>
%"></i><i class="history" style="width: <?php echo htmlspecialchars($_v['data_space']['historyPercent'], ENT_QUOTES);?>
%"></i></div>
	<div class="spacebar-legend">
		<span><i class="swatch files"></i>Files <b><?php echo htmlspecialchars($_v['data_space']['files'], ENT_QUOTES);?>
</b></span>
		<span><i class="swatch history"></i>History <b><?php echo htmlspecialchars($_v['data_space']['history'], ENT_QUOTES);?>
</b></span>
		<span class="faint"><?php echo htmlspecialchars($_v['data_space']['total'], ENT_QUOTES);?>
 in all<?php if($_v['data_space']['ignored']){?>
, and <?php echo htmlspecialchars($_v['data_space']['ignored'], ENT_QUOTES);?>
 git ignores<?php }?></span>
	</div>
</div>

</section>
<?php }?>
<section class="block">
<?php $_v['data_block'] = $_v['data']['block'];?>
<div class="block-head<?php if($_v['data_block']['empty']){?>
 is-empty<?php }?>">
	<h3><?php echo htmlspecialchars($_v['data_block']['title'], ENT_QUOTES); if($_v['data_block']['note']){?>
 <small><?php echo htmlspecialchars($_v['data_block']['note'], ENT_QUOTES);?>
</small><?php }?></h3>
<?php if($_v['data_block']['empty']){?>
	<p class="empty-line"><?php echo htmlspecialchars($_v['data_block']['empty'], ENT_QUOTES);?>
</p>
<?php }?><?php if($_v['data_block']['buttons']['items']){?>
	<div class="actions"><?php $_v['data_buttons'] = $_v['data_block']['buttons']; if(!empty($_v['data_buttons']['items']))foreach($_v['data_buttons']['items'] as $_v['button']){?><?php if($_v['button']['bare']){?>
	<button type="button" class="btn-icon"<?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i></button>
<?php }elseif($_v['button']['faint']){?>
	<span class="faint run-denied"><?php echo htmlspecialchars($_v['button']['faint'], ENT_QUOTES);?>
</span>
<?php }elseif($_v['button']['href']){?>
	<a class="<?php echo htmlspecialchars($_v['button']['className'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['button']['href'], ENT_QUOTES);?>
"<?php if($_v['button']['download']){?>
 download<?php }?><?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><?php if($_v['button']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['button']['label'], ENT_QUOTES);?>
</a>
<?php }else{?>
	<button type="button" class="<?php echo htmlspecialchars($_v['button']['className'], ENT_QUOTES);?>
"<?php if($_v['button']['disabled']){?>
 disabled<?php if($_v['button']['note']){?>
 title="<?php echo htmlspecialchars($_v['button']['note'], ENT_QUOTES);?>
"<?php }?><?php }?><?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><?php if($_v['button']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['button']['label'], ENT_QUOTES);?>
</button>
<?php }?><?php }?>
	</div>
<?php }?></div>

	<div class="table-wrap">
	<table class="table file-table">
		<thead><tr><th>Name</th><th class="num">Size</th><th class="hide-sm">Changed</th><th></th></tr></thead>
		<tbody>
<?php if(!empty($_v['data']['files']))foreach($_v['data']['files'] as $_v['row']){?>			<tr>
				<td class="key"><i class="<?php echo htmlspecialchars($_v['row']['iconClass'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php if($_v['row']['dir']){?>
 <a href="<?php echo htmlspecialchars($_v['row']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['name'], ENT_QUOTES);?>
/</a><?php }else{?>
 <a href="<?php echo htmlspecialchars($_v['row']['href'], ENT_QUOTES);?>
" data-artifact="<?php echo htmlspecialchars($_v['row']['path'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['name'], ENT_QUOTES);?>
</a><?php }?></td>
				<td class="num nowrap"><?php echo htmlspecialchars($_v['row']['size'], ENT_QUOTES);?>
</td>
				<td class="hide-sm nowrap" title="<?php echo htmlspecialchars($_v['row']['stamp'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['ago'], ENT_QUOTES);?>
</td>
				<td class="actions"><?php $_v['data_menu'] = $_v['row']['menu'];if(!$_v['data_menu']['empty']){?>
<details class="more-menu">
	<summary class="btn-icon" aria-haspopup="menu" aria-expanded="false" title="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
"><i class="ic ic-more" aria-hidden="true"></i></summary>
	<div class="more-list">
<?php if($_v['data_menu']['details']){?>
		<dl class="more-details">
<?php if(!empty($_v['data_menu']['details']))foreach($_v['data_menu']['details'] as $_v['detail']){?>			<dt><?php echo htmlspecialchars($_v['detail']['label'], ENT_QUOTES);?>
</dt><dd<?php if($_v['detail']['mono']){?>
 class="mono"<?php }?><?php if($_v['detail']['title']){?>
 title="<?php echo htmlspecialchars($_v['detail']['title'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['detail']['value'], ENT_QUOTES);?>
</dd>
<?php }?>		</dl>
<?php }?>		<div class="more-items" role="menu" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
">
<?php if(!empty($_v['data_menu']['groups']))foreach($_v['data_menu']['groups'] as $_v['index'] => $_v['group']){?><?php if($_v['index']){?>
			<hr class="more-sep">
<?php }?><?php if(!empty($_v['group']))foreach($_v['group'] as $_v['item']){?><?php if($_v['item']['href']){?>
			<a class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem" href="<?php echo htmlspecialchars($_v['item']['href'], ENT_QUOTES);?>
"<?php if($_v['item']['download']){?>
 download<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></a>
<?php }else{?>
			<button type="button" class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem"<?php if($_v['item']['disabled']){?>
 disabled<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></button>
<?php }?><?php }?><?php }?>
		</div>
	</div>
</details><?php }?>

				</td>
			</tr>
<?php }else{?>
			<tr class="empty"><td colspan="4">This folder is empty.</td></tr>
<?php }?>		</tbody>
	</table>
	</div>
</section>

<section class="block">
	<h3>History</h3>
	<?php $_v['data_filters'] = $_v['data']['filters'];?>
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


	<div class="table-wrap">
	<table class="table">
		<thead><tr><th>Created</th><th>Folder</th><th>Job</th><th>Run</th><th>Name</th><th class="hide-sm">Version</th><th>Size</th><th></th></tr></thead>
		<tbody>
<?php if(!empty($_v['data']['history']))foreach($_v['data']['history'] as $_v['row']){?>			<tr>
				<td class="nowrap" title="<?php echo htmlspecialchars($_v['row']['stamp'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['ago'], ENT_QUOTES);?>
</td>
<?php if($_v['row']['run']){?>
				<td><?php if($_v['row']['folderHref']){?>
<a href="<?php echo htmlspecialchars($_v['row']['folderHref'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['folder'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['row']['folder'], ENT_QUOTES); }?></td>
				<td><?php if($_v['row']['jobHref']){?>
<a href="<?php echo htmlspecialchars($_v['row']['jobHref'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['job'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['row']['job'], ENT_QUOTES); }?></td>
				<td><a class="faint mono" href="<?php echo htmlspecialchars($_v['row']['runHref'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['row']['run'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['short'], ENT_QUOTES);?>
</a></td>
<?php }else{?>
				<td colspan="3" class="dim">written over MCP or the API by <?php $_v['data_user'] = $_v['row']['user'];?>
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
<?php }?>				<td class="key"><?php if($_v['row']['commit']){?>
<a href="<?php echo htmlspecialchars($_v['row']['nameHref'], ENT_QUOTES);?>
" data-artifact="<?php echo htmlspecialchars($_v['row']['path'], ENT_QUOTES);?>
" data-version="<?php echo htmlspecialchars($_v['row']['commit'], ENT_QUOTES);?>
" title="View this version"><?php echo htmlspecialchars($_v['row']['name'], ENT_QUOTES);?>
</a><?php }elseif($_v['row']['nameHref']){?>
<a href="<?php echo htmlspecialchars($_v['row']['nameHref'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['name'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['row']['name'], ENT_QUOTES); }?></td>
				<td class="hide-sm"><?php if($_v['row']['commit']){?>
<span class="faint mono" title="<?php echo htmlspecialchars($_v['row']['commit'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['row']['version'], ENT_QUOTES);?>
</span><?php }else{?>
<span class="faint">kept apart</span><?php }?></td>
				<td class="nowrap"><?php echo htmlspecialchars($_v['row']['size'], ENT_QUOTES);?>
</td>
				<td class="actions"><?php $_v['data_menu'] = $_v['row']['menu'];if(!$_v['data_menu']['empty']){?>
<details class="more-menu">
	<summary class="btn-icon" aria-haspopup="menu" aria-expanded="false" title="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
"><i class="ic ic-more" aria-hidden="true"></i></summary>
	<div class="more-list">
<?php if($_v['data_menu']['details']){?>
		<dl class="more-details">
<?php if(!empty($_v['data_menu']['details']))foreach($_v['data_menu']['details'] as $_v['detail']){?>			<dt><?php echo htmlspecialchars($_v['detail']['label'], ENT_QUOTES);?>
</dt><dd<?php if($_v['detail']['mono']){?>
 class="mono"<?php }?><?php if($_v['detail']['title']){?>
 title="<?php echo htmlspecialchars($_v['detail']['title'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['detail']['value'], ENT_QUOTES);?>
</dd>
<?php }?>		</dl>
<?php }?>		<div class="more-items" role="menu" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
">
<?php if(!empty($_v['data_menu']['groups']))foreach($_v['data_menu']['groups'] as $_v['index'] => $_v['group']){?><?php if($_v['index']){?>
			<hr class="more-sep">
<?php }?><?php if(!empty($_v['group']))foreach($_v['group'] as $_v['item']){?><?php if($_v['item']['href']){?>
			<a class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem" href="<?php echo htmlspecialchars($_v['item']['href'], ENT_QUOTES);?>
"<?php if($_v['item']['download']){?>
 download<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></a>
<?php }else{?>
			<button type="button" class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem"<?php if($_v['item']['disabled']){?>
 disabled<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></button>
<?php }?><?php }?><?php }?>
		</div>
	</div>
</details><?php }?>

				</td>
			</tr>
<?php }else{?>
			<tr class="empty"><td colspan="8">No artifacts yet. Files a job writes to <code>$TASK_UI_ARTIFACTS</code> appear here.</td></tr>
<?php }?>		</tbody>
	</table>
	</div>
</section>
