<?php $_v=&$this->vars; if($_v['data']['spaces']){?>

			<div class="workspace-picker">
<?php if($_v['data']['multiple']){?>

				<details class="workspace-switch">
					<summary class="workspace-pick" title="Switch workspace" aria-label="Switch workspace">
						<i class="ic ic-<?php echo htmlspecialchars($_v['data']['selected']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i>
						<span class="workspace-pick-text">
							<span class="workspace-pick-title" data-workspace-title><?php echo htmlspecialchars($_v['data']['selected']['title'], ENT_QUOTES);?>
</span>
							<span class="workspace-pick-meta"><span data-workspace-projects><?php echo htmlspecialchars($_v['data']['selected']['projectsLabel'], ENT_QUOTES);?>
</span>, <span data-workspace-folders><?php echo htmlspecialchars($_v['data']['selected']['foldersLabel'], ENT_QUOTES);?>
</span></span>
						</span>
						<i class="ic ic-chev chev" aria-hidden="true"></i>
					</summary>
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
<?php }else{?>

				<div class="workspace-pick single" title="<?php echo htmlspecialchars($_v['data']['selected']['title'], ENT_QUOTES);?>
">
					<i class="ic ic-<?php echo htmlspecialchars($_v['data']['selected']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i>
					<span class="workspace-pick-text">
						<span class="workspace-pick-title"><?php echo htmlspecialchars($_v['data']['selected']['title'], ENT_QUOTES);?>
</span>
						<span class="workspace-pick-meta"><?php echo htmlspecialchars($_v['data']['selected']['projectsLabel'], ENT_QUOTES);?>
, <?php echo htmlspecialchars($_v['data']['selected']['foldersLabel'], ENT_QUOTES);?>
</span>
					</span>
				</div>
<?php } if($_v['chrome']['path'] == "/" && $_v['data']['views']){?>

				<nav class="workspace-views">
<?php if(!empty($_v['data']['views']))foreach($_v['data']['views'] as $_v['view']){?>
					<a class="workspace-view<?php if($_v['view']['active']){?>
 active<?php }?>" href="<?php echo htmlspecialchars($_v['view']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['view']['title'], ENT_QUOTES);?>
</a>
<?php }?>
				</nav>
<?php if($_v['chrome']['workflows']){ $_v['data_workflows'] = $_v['chrome']['workflows'];?>
				<div class="flows workspace-flows"><?php if(!empty($_v['data_workflows']))foreach($_v['data_workflows'] as $_v['flow']){ if(!$_v['flow']['hidden']){?>
					<div class="flow<?php if($_v['flow']['active']){?>
 active<?php }?>">
						<i class="shebang<?php if($_v['flow']['running']){?>
 running<?php }?>" aria-hidden="true">#!</i>
						<a class="name" href="<?php echo htmlspecialchars($_v['flow']['href'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['flow']['title'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['flow']['name'], ENT_QUOTES);?>
</a>
<?php if($_v['flow']['running']){?>
						<a class="play" href="<?php echo htmlspecialchars($_v['flow']['href'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['flow']['name'], ENT_QUOTES);?>
, running" aria-label="Watch <?php echo htmlspecialchars($_v['flow']['name'], ENT_QUOTES);?>
"><i class="ic ic-eye" aria-hidden="true"></i></a>
<?php }elseif($_v['flow']['canRun']){?>
						<button type="button" class="play" data-workflow-run="<?php echo htmlspecialchars($_v['flow']['id'], ENT_QUOTES);?>
"<?php if($_v['flow']['prompted']){?>
 data-workflow-prompt="<?php echo htmlspecialchars($_v['flow']['name'], ENT_QUOTES);?>
"<?php }?> title="Run <?php echo htmlspecialchars($_v['flow']['name'], ENT_QUOTES);?>
" aria-label="Run <?php echo htmlspecialchars($_v['flow']['name'], ENT_QUOTES);?>
"><i class="ic ic-play" aria-hidden="true"></i></button>
<?php }?>
					</div>
<?php } }?>
				</div>
<?php } }?>
			</div>
<?php }?>
