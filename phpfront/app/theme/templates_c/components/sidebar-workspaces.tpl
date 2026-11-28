<?php $_v=&$this->vars; if($_v['data']['spaces']){?>
			<nav class="workspaces" aria-label="Workspaces">
				<h3 class="section-title">Workspaces</h3>
<?php if(!empty($_v['data']['spaces']))foreach($_v['data']['spaces'] as $_v['space']){?>
				<a class="workspace-choice" href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['space']['href'], ENT_QUOTES);?>
">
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
<?php }?>			</nav>
<?php }?>
