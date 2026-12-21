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


<form class="form" data-api="/api/keys/upload" data-method="POST" data-next="/settings/keys?notice=Key+uploaded"><?php $_v['data_keyname'] = $_v['data']['name'];?>
<div class="field">
	<label for="key-name">Name</label>
	<input type="text" id="key-name" name="name" value="<?php echo htmlspecialchars($_v['data_keyname']['value'], ENT_QUOTES);?>
" required pattern="<?php echo htmlspecialchars($_v['data_keyname']['pattern'], ENT_QUOTES);?>
" spellcheck="false" autocomplete="off">
	<small class="faint">Lower case letters, digits, dashes and underscores; the algorithm follows, as deploy_ed25519.</small>
</div>
<?php $_v['data_key_upload'] = ["prefix" => "up", "rows" => 10, "name" => false, "comment" => "task-ui"];?>
	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-file">Private key file</label>
		<input type="file" id="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-file" data-read-into="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-content">
	</div>
	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-content">Or paste the private key</label>
		<textarea id="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-content" name="content" rows="<?php echo htmlspecialchars($_v['data_key_upload']['rows'], ENT_QUOTES);?>
" spellcheck="false" autocomplete="off" placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" required></textarea>
	</div>
<?php if($_v['data_key_upload']['name']){?>
	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-name">Name</label>
		<input type="text" id="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-name" name="name" value="" autocomplete="off" placeholder="deploy">
		<small class="faint">Lower case letters, digits, dashes and underscores; empty is ssh.</small>
	</div>
<?php }?>	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-comment">Comment</label>
		<input type="text" id="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-comment" name="comment" value="<?php echo htmlspecialchars($_v['data_key_upload']['comment'], ENT_QUOTES);?>
">
	</div>

	<div class="field" role="radiogroup" aria-labelledby="key-purpose-label">
	<span class="label" id="key-purpose-label">Purpose</span>
	<label class="check"><input type="radio" name="purpose" value="ssh" checked> SSH key</label>
	<small class="faint">Runs, git and logins authenticate with it.</small>
	<label class="check"><input type="radio" name="purpose" value="encrypt"> Encryption key</label>
	<small class="faint">ed25519 or RSA; encrypts the secrets, never handed out.</small>
</div>
	<?php $_v['data_whofield'] = $_v['data']['who'];?>
<div class="field">
	<span class="label">Who gets it</span><div class="whofield<?php if($_v['data_whofield']['compact']){?>
 compact<?php }?>" data-who-empty="<?php echo htmlspecialchars($_v['data_whofield']['empty'], ENT_QUOTES);?>
">
	<div class="checks who-roles">
		<span class="faint">Roles</span><?php if(!empty($_v['data_whofield']['roles']))foreach($_v['data_whofield']['roles'] as $_v['role']){?>
		<label class="check"><input type="checkbox" name="<?php echo htmlspecialchars($_v['data_whofield']['name'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['role']['name'], ENT_QUOTES);?>
" data-type="<?php echo htmlspecialchars($_v['data_whofield']['type'], ENT_QUOTES);?>
"<?php if($_v['role']['checked']){?>
 checked<?php }?>> <?php echo htmlspecialchars($_v['role']['name'], ENT_QUOTES);?>
 <small class="count">· <?php echo htmlspecialchars($_v['role']['count'], ENT_QUOTES);?>
</small></label><?php }?>
	</div>
	<div class="checks who-users">
		<span class="faint">Users</span>
		<ul class="who-list"><?php if(!empty($_v['data_whofield']['users']))foreach($_v['data_whofield']['users'] as $_v['user']){?>
		<li><label class="check who-user" data-role="<?php echo htmlspecialchars($_v['user']['role'], ENT_QUOTES);?>
"><input type="checkbox" name="<?php echo htmlspecialchars($_v['data_whofield']['userName'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['user']['name'], ENT_QUOTES);?>
" data-type="<?php echo htmlspecialchars($_v['data_whofield']['type'], ENT_QUOTES);?>
"<?php if($_v['user']['checked']){?>
 checked<?php }?>> <?php echo htmlspecialchars($_v['user']['name'], ENT_QUOTES);?>
 <small class="role"><?php echo htmlspecialchars($_v['user']['role'], ENT_QUOTES);?>
</small> <small class="who-state"></small></label></li><?php }?><?php if(!empty($_v['data_whofield']['extra']))foreach($_v['data_whofield']['extra'] as $_v['other']){?>
		<li><label class="check who-user" data-role=""><input type="checkbox" name="<?php echo htmlspecialchars($_v['data_whofield']['userName'], ENT_QUOTES);?>
" value="<?php echo htmlspecialchars($_v['other'], ENT_QUOTES);?>
" data-type="<?php echo htmlspecialchars($_v['data_whofield']['type'], ENT_QUOTES);?>
" checked> <?php echo htmlspecialchars($_v['other'], ENT_QUOTES);?>
 <small class="role">no such user</small> <small class="who-state"></small></label></li><?php }?>
		</ul>
	</div><?php if(!$_v['data_whofield']['compact']){?>

	<p class="dim who-summary"></p><?php }?>
</div>
	<small class="faint">Their runs get the key through the ssh agent; check any roles and users, or none to keep it from every run.</small>
</div>
	<?php $_v['data_foot'] = ["cancel" => $_v['data']['cancel'], "dialog" => false, "small" => false, "submit" => "Add key"];?>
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
<?php if($_v['data']['trail']){ $_v['data_trail'] = $_v['data']['trail'];?>
<nav class="setup-trail" aria-label="Setup steps">
<?php if($_v['data_trail']['previous']){?>
	<a class="btn btn-sm" href="<?php echo htmlspecialchars($_v['data_trail']['previous']['href'], ENT_QUOTES);?>
" rel="prev"><i class="ic ic-chev back" aria-hidden="true"></i>Previous: <?php echo htmlspecialchars($_v['data_trail']['previous']['name'], ENT_QUOTES);?>
</a>
<?php }?>	<ol class="steps">
<?php if(!empty($_v['data_trail']['steps']))foreach($_v['data_trail']['steps'] as $_v['step']){?>		<li><?php if($_v['step']['current']){?>
<b aria-current="step"><?php echo htmlspecialchars($_v['step']['name'], ENT_QUOTES);?>
</b><?php }else{?>
<a href="<?php echo htmlspecialchars($_v['step']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['step']['name'], ENT_QUOTES);?>
</a><?php }?></li>
<?php }?>	</ol>
<?php if($_v['data_trail']['next']){?>
	<a class="btn btn-sm" href="<?php echo htmlspecialchars($_v['data_trail']['next']['href'], ENT_QUOTES);?>
" rel="next">Next: <?php echo htmlspecialchars($_v['data_trail']['next']['name'], ENT_QUOTES);?>
<i class="ic ic-chev" aria-hidden="true"></i></a>
<?php }?></nav>
<?php }?>
