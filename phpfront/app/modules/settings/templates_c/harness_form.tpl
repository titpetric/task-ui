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


<form class="form" data-api="<?php echo htmlspecialchars($_v['data']['action'], ENT_QUOTES);?>
" data-method="<?php echo htmlspecialchars($_v['data']['method'], ENT_QUOTES);?>
" data-next="<?php echo htmlspecialchars($_v['data']['next'], ENT_QUOTES);?>
">
<?php if($_v['data']['editing']){?>
	<div class="field">
		<span class="label">ID</span>
		<div class="mono"><?php echo htmlspecialchars($_v['data']['id'], ENT_QUOTES);?>
</div>
		<small class="faint">The ID is fixed; an agent profile names the harness by it.</small>
	</div>
<?php }else{?>
	<div class="field">
		<label for="h-id">ID</label>
		<input type="text" id="h-id" name="id" value="<?php echo htmlspecialchars($_v['data']['id'], ENT_QUOTES);?>
" pattern="[a-z0-9][a-z0-9-]<?php echo htmlspecialchars($_v['0'],31, ENT_QUOTES);?>
" spellcheck="false" autocomplete="off" required>
		<small class="faint">Lowercase letters, digits and dashes; an agent profile names the harness by it.</small>
	</div>
<?php }?>	<div class="field">
		<label class="check"><input type="checkbox" name="enabled"<?php if($_v['data']['enabled']){?>
 checked<?php }?>> Enabled</label>
		<small class="faint">Off keeps the definition, greys it out here and leaves it out of profiles and built-ins.</small>
	</div>
	<div class="field">
		<label for="h-name">Name</label>
		<input type="text" id="h-name" name="name" value="<?php echo htmlspecialchars($_v['data']['name'], ENT_QUOTES);?>
" required spellcheck="false" autocomplete="off">
	</div>
	<div class="field">
		<label for="h-command">Command</label>
		<input type="text" id="h-command" name="command" value="<?php echo htmlspecialchars($_v['data']['command'], ENT_QUOTES);?>
" required placeholder="opencode" spellcheck="false" autocomplete="off">
		<small class="faint">The executable task-ui starts, found on the run's PATH.</small>
	</div>
	<div class="field">
		<label for="h-args">Arguments <span class="faint">comma separated</span></label>
		<input type="text" id="h-args" name="args" value="<?php echo htmlspecialchars($_v['data']['args'], ENT_QUOTES);?>
" data-type="list" placeholder="run, <?php echo htmlspecialchars($_v['prompt'], ENT_QUOTES);?>
" spellcheck="false" autocomplete="off">
		<small class="faint">Use <code><?php echo htmlspecialchars($_v['prompt'], ENT_QUOTES);?>
</code> for the task, <code><?php echo htmlspecialchars($_v['system'], ENT_QUOTES);?>
</code> for system instructions, <code><?php echo htmlspecialchars($_v['model'], ENT_QUOTES);?>
</code> for the model and <code><?php echo htmlspecialchars($_v['dir'], ENT_QUOTES);?>
</code> for the working directory. Without <code><?php echo htmlspecialchars($_v['prompt'], ENT_QUOTES);?>
</code>, the task goes to stdin.</small>
	</div>
	<div class="field">
		<label for="h-start-args">Start session arguments <span class="faint">comma separated</span></label>
		<input type="text" id="h-start-args" name="start_args" value="<?php echo htmlspecialchars($_v['data']['start_args'], ENT_QUOTES);?>
" data-type="list" placeholder="--session-id, <?php echo htmlspecialchars($_v['session'], ENT_QUOTES);?>
" spellcheck="false" autocomplete="off">
		<small class="faint">Appended when a thread starts its named session. <code><?php echo htmlspecialchars($_v['session'], ENT_QUOTES);?>
</code> is the session ID and <code><?php echo htmlspecialchars($_v['thread'], ENT_QUOTES);?>
</code> the thread ID.</small>
	</div>
	<div class="field">
		<label for="h-resume-args">Resume session arguments <span class="faint">comma separated</span></label>
		<input type="text" id="h-resume-args" name="resume_args" value="<?php echo htmlspecialchars($_v['data']['resume_args'], ENT_QUOTES);?>
" data-type="list" placeholder="--resume, <?php echo htmlspecialchars($_v['session'], ENT_QUOTES);?>
" spellcheck="false" autocomplete="off">
		<small class="faint">Appended when a thread continues its named session, with <code><?php echo htmlspecialchars($_v['session'], ENT_QUOTES);?>
</code> and <code><?php echo htmlspecialchars($_v['thread'], ENT_QUOTES);?>
</code>.</small>
	</div>
	<div class="field">
		<label for="h-install">Install command <span class="faint">optional</span></label>
		<input type="text" id="h-install" name="install" value="<?php echo htmlspecialchars($_v['data']['install'], ENT_QUOTES);?>
" placeholder="npm install -g opencode-ai" spellcheck="false" autocomplete="off">
		<small class="faint">Run by the Install action on the Harnesses page as the task-ui process.</small>
	</div>
	<div class="field">
		<label for="h-description">Description <span class="faint">optional</span></label>
		<input type="text" id="h-description" name="description" value="<?php echo htmlspecialchars($_v['data']['description'], ENT_QUOTES);?>
" autocomplete="off">
	</div>
	<?php $_v['data_foot'] = ["cancel" => $_v['data']['cancel'], "dialog" => false, "small" => false, "submit" => $_v['data']['submit']];?>
<div class="form-foot">
<?php if($_v['data_foot']['cancel']){ if($_v['data_foot']['dialog']){?>
		<button type="button" class="<?php if($_v['data_foot']['small']){?>
btn btn-sm<?php }else{?>
btn<?php }?>" data-dialog-close>Cancel</button>
<?php }else{?>
		<a class="<?php if($_v['data_foot']['small']){?>
btn btn-sm<?php }else{?>
btn<?php }?>" href="<?php echo htmlspecialchars($_v['data_foot']['cancel'], ENT_QUOTES);?>
">Cancel</a>
<?php }?><?php }?>		<button class="btn btn-primary<?php if($_v['data_foot']['small']){?>
 btn-sm<?php }?>" type="submit"><?php echo htmlspecialchars($_v['data_foot']['submit'], ENT_QUOTES);?>
</button>
</div>

</form>
