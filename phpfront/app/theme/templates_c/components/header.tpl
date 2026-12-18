<?php $_v=&$this->vars; if($_v['data']['can']['prompt/edit'] && $_v['data']['can']['prompt/view'] && $_v['data']['can']['note/view'] && $_v['data']['claude'] && $_v['data']['prompt']['folder']){?>
	<header class="top" data-prompt-folder="<?php echo htmlspecialchars($_v['data']['prompt']['folder'], ENT_QUOTES);?>
" data-prompt-dir="<?php echo htmlspecialchars($_v['data']['prompt']['dir'], ENT_QUOTES);?>
" data-prompt-run="<?php echo htmlspecialchars($_v['data']['prompt']['run'], ENT_QUOTES);?>
" data-prompt-label="<?php echo htmlspecialchars($_v['data']['prompt']['label'], ENT_QUOTES);?>
" data-prompt-href="<?php echo htmlspecialchars($_v['data']['prompt']['href'], ENT_QUOTES);?>
">
<?php }else{?>
	<header class="top">
<?php }?>		<button type="button" class="btn-icon menu-toggle" id="menu-toggle" aria-label="Menu" aria-controls="side" aria-expanded="false"><i class="ic ic-menu" aria-hidden="true"></i></button>
		<h1><a href="<?php echo htmlspecialchars($_v['data']['base'], ENT_QUOTES);?>
/"><span>TaskUI</span><svg class="logo" viewBox="0 0 32 32" aria-hidden="true"><rect width="32" height="32" rx="3"/><path class="prompt" d="M8 10l6 6-6 6"/><path class="cursor" d="M16 23h8"/></svg>
</a></h1>
<?php if($_v['data']['workspacePicker']){ $_v['data_chrome'] = $_v['data']; $_v['data'] = $_v['data_chrome']['workspacePicker']; if($_v['data']['spaces']){?>

		<div class="workspace-picker" data-workspace-picker>
<?php if($_v['data']['selected']){?>

			<a class="workspace-pick workspace-home" href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['data']['selected']['href'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['data']['selected']['title'], ENT_QUOTES);?>
 dashboard">
				<i class="ic ic-<?php echo htmlspecialchars($_v['data']['selected']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i>
				<span class="workspace-pick-text">
					<span class="workspace-pick-title" data-workspace-title><?php echo htmlspecialchars($_v['data']['selected']['title'], ENT_QUOTES);?>
</span>
					<span class="workspace-pick-meta"><span data-workspace-projects><?php echo htmlspecialchars($_v['data']['selected']['projectsLabel'], ENT_QUOTES);?>
</span>, <span data-workspace-folders><?php echo htmlspecialchars($_v['data']['selected']['foldersLabel'], ENT_QUOTES);?>
</span></span>
				</span>
			</a>
<?php }else{?>

			<span class="workspace-pick workspace-pick-none" title="<?php echo htmlspecialchars($_v['data']['countLabel'], ENT_QUOTES);?>
">
				<i class="ic ic-folder" aria-hidden="true"></i>
				<span class="workspace-pick-text">
					<span class="workspace-pick-title" data-workspace-title><?php echo htmlspecialchars($_v['data']['countLabel'], ENT_QUOTES);?>
</span>
				</span>
			</span>
<?php }?>
			<details class="workspace-switch">
				<summary class="workspace-toggle" title="Switch workspace" aria-label="Switch workspace" aria-haspopup="menu"><i class="ic ic-chev chev" aria-hidden="true"></i></summary>
				<div class="workspace-options" role="menu">
<?php if(!empty($_v['data']['spaces']))foreach($_v['data']['spaces'] as $_v['space']){?>
					<a class="workspace-option<?php if($_v['space']['id'] == $_v['data']['current']){?>
 selected<?php }?>" href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['space']['href'], ENT_QUOTES);?>
" role="menuitem"<?php if($_v['space']['id'] == $_v['data']['current']){?>
 aria-current="true"<?php }?>>
						<i class="ic ic-<?php echo htmlspecialchars($_v['space']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i>
						<span class="workspace-pick-text">
							<span class="workspace-pick-title"><?php echo htmlspecialchars($_v['space']['title'], ENT_QUOTES);?>
</span>
							<span class="workspace-pick-meta"><?php echo htmlspecialchars($_v['space']['projectsLabel'], ENT_QUOTES);?>
, <?php echo htmlspecialchars($_v['space']['foldersLabel'], ENT_QUOTES);?>
</span>
						</span>
					</a>
<?php }?>
				</div>
			</details>
		</div>
<?php } $_v['data'] = $_v['data_chrome']; }?>
		<span class="spacer"></span>
		<?php if($_v['chrome']['can']['note/view']){?>
<details class="notes-bell" id="notes-bell" data-notes-bell>
	<summary class="btn-icon bell-icon" aria-label="Chats" aria-haspopup="menu" title="Chats"><i class="ic ic-bell" aria-hidden="true"></i><span class="bell-count" id="notes-bell-count" hidden></span></summary>
	<div class="notes-bell-menu" role="menu">
		<p class="notes-bell-empty faint">No chat yet. Pick someone on a thread to start one.</p>
		<div class="notes-bell-items" id="notes-bell-items"></div>
	</div>
</details>
<?php }?>

		<details class="user" id="user-menu">
			<summary aria-label="<?php echo htmlspecialchars($_v['data']['user']['name'], ENT_QUOTES);?>
, <?php echo htmlspecialchars($_v['data']['user']['role'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['data']['user']['name'], ENT_QUOTES);?>
"><span class="avatar role-<?php echo htmlspecialchars($_v['data']['user']['role'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data']['user']['initials'], ENT_QUOTES);?>
</span></summary>
			<div class="user-menu">
				<div class="who"><b><?php echo htmlspecialchars($_v['data']['user']['name'], ENT_QUOTES);?>
</b><span><?php echo htmlspecialchars($_v['data']['user']['role'], ENT_QUOTES);?>
</span></div>
				<a href="<?php echo htmlspecialchars($_v['data']['base'], ENT_QUOTES);?>
/users/<?php echo htmlspecialchars($_v['data']['user']['name'], ENT_QUOTES);?>
"><i class="ic ic-users" aria-hidden="true"></i>Profile</a>
				<a href="<?php echo htmlspecialchars($_v['data']['base'], ENT_QUOTES);?>
/users/<?php echo htmlspecialchars($_v['data']['user']['name'], ENT_QUOTES);?>
/settings"><i class="ic ic-settings" aria-hidden="true"></i>Your settings</a>
				<?php if($_v['data']['settings']){?>

				<a href="<?php echo htmlspecialchars($_v['data']['base'], ENT_QUOTES);?>
/settings"><i class="ic ic-server" aria-hidden="true"></i>Instance settings</a>
				<?php }?>
				<form method="post" action="/logout"><button type="submit"><i class="ic ic-logout" aria-hidden="true"></i>Logout</button></form>
			</div>
		</details>
	</header>
