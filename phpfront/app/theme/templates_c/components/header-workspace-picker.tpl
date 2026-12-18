<?php $_v=&$this->vars; if($_v['data']['spaces']){?>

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
<?php }?>
