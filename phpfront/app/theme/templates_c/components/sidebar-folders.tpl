<?php $_v=&$this->vars;?>
			<nav class="folders">
<?php if(!empty($_v['data']))foreach($_v['data'] as $_v['group']){ if($_v['group']['workspace']){ $_v['data_workspace'] = $_v['group']; if($_v['data_workspace']['top']){?>

<details class="workspace<?php if($_v['data_workspace']['active']){?>
 active<?php }?>" data-project="<?php echo htmlspecialchars($_v['data_workspace']['id'], ENT_QUOTES);?>
"<?php if($_v['data_workspace']['id'] !== $_v['chrome']['workspacePicker']['current']){?>
 hidden<?php }?> open>
	<summary<?php if($_v['data_workspace']['here']){?>
 class="active"<?php }?> title="<?php echo htmlspecialchars($_v['data_workspace']['title'], ENT_QUOTES);?>
">
		<i class="ic ic-chev chev" aria-hidden="true"></i>
		<a class="section<?php if($_v['data_workspace']['here']){?>
 active<?php }?>" href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['data_workspace']['href'], ENT_QUOTES);?>
" data-folder="<?php echo htmlspecialchars($_v['data_workspace']['id'], ENT_QUOTES);?>
">
			<span><?php echo htmlspecialchars($_v['data_workspace']['name'], ENT_QUOTES);?>
</span>
<?php if($_v['data_workspace']['bad']){?>
<small class="bad" title="<?php echo htmlspecialchars($_v['data_workspace']['badTitle'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_workspace']['badge'], ENT_QUOTES);?>
</small><?php }else{?>
<small><?php echo htmlspecialchars($_v['data_workspace']['count'], ENT_QUOTES);?>
</small><?php }?>
		</a>
	</summary>
<?php if(!empty($_v['data_workspace']['projects']))foreach($_v['data_workspace']['projects'] as $_v['project']){?><?php $_v['data_project'] = $_v['project'];?>
				<div class="project<?php if($_v['data_project']['active']){?>
 active<?php }?><?php if($_v['data_project']['untracked']){?>
 untracked<?php }?><?php if($_v['data_project']['missing']){?>
 missing<?php }?>" data-project="<?php echo htmlspecialchars($_v['data_project']['id'], ENT_QUOTES);?>
"<?php if($_v['data_project']['hidden']){?>
 hidden<?php }?>>
					<a class="section<?php if($_v['data_project']['here']){?>
 active<?php }?>" href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['data_project']['href'], ENT_QUOTES);?>
" data-folder="<?php echo htmlspecialchars($_v['data_project']['id'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['data_project']['title'], ENT_QUOTES);?>
">
<?php $_v['data_icon'] = $_v['data_project'];?>
<i class="ic ic-<?php echo htmlspecialchars($_v['data_icon']['icon'], ENT_QUOTES); if($_v['data_icon']['dirty']){?>
 dirty<?php }?>"<?php if($_v['data_icon']['dirty']){?>
 title="<?php echo htmlspecialchars($_v['data_icon']['changed'], ENT_QUOTES);?>
"<?php }?>></i><span><?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
</span>
<?php if($_v['data_project']['bad']){?>
<small class="bad" title="<?php echo htmlspecialchars($_v['data_project']['badTitle'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_project']['badge'], ENT_QUOTES);?>
</small><?php }elseif($_v['data_project']['counted']){?>
<small><?php echo htmlspecialchars($_v['data_project']['count'], ENT_QUOTES);?>
</small><?php }?>
					</a>
<?php if($_v['data_project']['missing'] && $_v['data_project']['canDelete']){?>
					<button type="button" class="btn-icon sidebar-hide" data-delete="<?php echo htmlspecialchars($_v['data_project']['deleteApi'], ENT_QUOTES);?>
" data-confirm="<?php echo htmlspecialchars($_v['data_project']['deleteConfirm'], ENT_QUOTES);?>
" data-confirm-ok="Remove" data-next="reload" data-notice="Removed from sidebar" title="Remove from sidebar" aria-label="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar"><i class="ic ic-trash" aria-hidden="true"></i></button>
<?php }elseif($_v['data_project']['canHide']){?>
					<button type="button" class="btn-icon sidebar-hide" data-api="<?php echo htmlspecialchars($_v['data_project']['hideApi'], ENT_QUOTES);?>
" data-method="PUT" data-body="<?php echo htmlspecialchars($_v['data_project']['hideBody'], ENT_QUOTES);?>
" data-confirm="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar? The folder stays on disk." data-confirm-ok="Remove" data-next="reload" data-notice="Removed from sidebar" title="Remove from sidebar" aria-label="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar"><i class="ic ic-x" aria-hidden="true"></i></button>
<?php }?>				</div>
<?php }?>
</details>
<?php }else{if(!empty($_v['data_workspace']['projects']))foreach($_v['data_workspace']['projects'] as $_v['project']){?><?php $_v['data_project'] = $_v['project'];?>
				<div class="project<?php if($_v['data_project']['active']){?>
 active<?php }?><?php if($_v['data_project']['untracked']){?>
 untracked<?php }?><?php if($_v['data_project']['missing']){?>
 missing<?php }?>" data-project="<?php echo htmlspecialchars($_v['data_project']['id'], ENT_QUOTES);?>
"<?php if($_v['data_project']['hidden']){?>
 hidden<?php }?>>
					<a class="section<?php if($_v['data_project']['here']){?>
 active<?php }?>" href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['data_project']['href'], ENT_QUOTES);?>
" data-folder="<?php echo htmlspecialchars($_v['data_project']['id'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['data_project']['title'], ENT_QUOTES);?>
">
<?php $_v['data_icon'] = $_v['data_project'];?>
<i class="ic ic-<?php echo htmlspecialchars($_v['data_icon']['icon'], ENT_QUOTES); if($_v['data_icon']['dirty']){?>
 dirty<?php }?>"<?php if($_v['data_icon']['dirty']){?>
 title="<?php echo htmlspecialchars($_v['data_icon']['changed'], ENT_QUOTES);?>
"<?php }?>></i><span><?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
</span>
<?php if($_v['data_project']['bad']){?>
<small class="bad" title="<?php echo htmlspecialchars($_v['data_project']['badTitle'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_project']['badge'], ENT_QUOTES);?>
</small><?php }elseif($_v['data_project']['counted']){?>
<small><?php echo htmlspecialchars($_v['data_project']['count'], ENT_QUOTES);?>
</small><?php }?>
					</a>
<?php if($_v['data_project']['missing'] && $_v['data_project']['canDelete']){?>
					<button type="button" class="btn-icon sidebar-hide" data-delete="<?php echo htmlspecialchars($_v['data_project']['deleteApi'], ENT_QUOTES);?>
" data-confirm="<?php echo htmlspecialchars($_v['data_project']['deleteConfirm'], ENT_QUOTES);?>
" data-confirm-ok="Remove" data-next="reload" data-notice="Removed from sidebar" title="Remove from sidebar" aria-label="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar"><i class="ic ic-trash" aria-hidden="true"></i></button>
<?php }elseif($_v['data_project']['canHide']){?>
					<button type="button" class="btn-icon sidebar-hide" data-api="<?php echo htmlspecialchars($_v['data_project']['hideApi'], ENT_QUOTES);?>
" data-method="PUT" data-body="<?php echo htmlspecialchars($_v['data_project']['hideBody'], ENT_QUOTES);?>
" data-confirm="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar? The folder stays on disk." data-confirm-ok="Remove" data-next="reload" data-notice="Removed from sidebar" title="Remove from sidebar" aria-label="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar"><i class="ic ic-x" aria-hidden="true"></i></button>
<?php }?>				</div>
<?php } }}else{ $_v['data_project'] = $_v['group']; if($_v['chrome']['workspacePicker']['current'] !== ""){ $_v['data_project']["hidden"] = true; }?>				<div class="project<?php if($_v['data_project']['active']){?>
 active<?php }?><?php if($_v['data_project']['untracked']){?>
 untracked<?php }?><?php if($_v['data_project']['missing']){?>
 missing<?php }?>" data-project="<?php echo htmlspecialchars($_v['data_project']['id'], ENT_QUOTES);?>
"<?php if($_v['data_project']['hidden']){?>
 hidden<?php }?>>
					<a class="section<?php if($_v['data_project']['here']){?>
 active<?php }?>" href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['data_project']['href'], ENT_QUOTES);?>
" data-folder="<?php echo htmlspecialchars($_v['data_project']['id'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['data_project']['title'], ENT_QUOTES);?>
">
<?php $_v['data_icon'] = $_v['data_project'];?>
<i class="ic ic-<?php echo htmlspecialchars($_v['data_icon']['icon'], ENT_QUOTES); if($_v['data_icon']['dirty']){?>
 dirty<?php }?>"<?php if($_v['data_icon']['dirty']){?>
 title="<?php echo htmlspecialchars($_v['data_icon']['changed'], ENT_QUOTES);?>
"<?php }?>></i><span><?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
</span>
<?php if($_v['data_project']['bad']){?>
<small class="bad" title="<?php echo htmlspecialchars($_v['data_project']['badTitle'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_project']['badge'], ENT_QUOTES);?>
</small><?php }elseif($_v['data_project']['counted']){?>
<small><?php echo htmlspecialchars($_v['data_project']['count'], ENT_QUOTES);?>
</small><?php }?>
					</a>
<?php if($_v['data_project']['missing'] && $_v['data_project']['canDelete']){?>
					<button type="button" class="btn-icon sidebar-hide" data-delete="<?php echo htmlspecialchars($_v['data_project']['deleteApi'], ENT_QUOTES);?>
" data-confirm="<?php echo htmlspecialchars($_v['data_project']['deleteConfirm'], ENT_QUOTES);?>
" data-confirm-ok="Remove" data-next="reload" data-notice="Removed from sidebar" title="Remove from sidebar" aria-label="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar"><i class="ic ic-trash" aria-hidden="true"></i></button>
<?php }elseif($_v['data_project']['canHide']){?>
					<button type="button" class="btn-icon sidebar-hide" data-api="<?php echo htmlspecialchars($_v['data_project']['hideApi'], ENT_QUOTES);?>
" data-method="PUT" data-body="<?php echo htmlspecialchars($_v['data_project']['hideBody'], ENT_QUOTES);?>
" data-confirm="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar? The folder stays on disk." data-confirm-ok="Remove" data-next="reload" data-notice="Removed from sidebar" title="Remove from sidebar" aria-label="Remove <?php echo htmlspecialchars($_v['data_project']['name'], ENT_QUOTES);?>
 from the sidebar"><i class="ic ic-x" aria-hidden="true"></i></button>
<?php }?>				</div>

<?php } }else{?>

				<div class="empty">No folders yet. <?php if($_v['chrome']['can']['project/edit'] && $_v['chrome']['workspace']){?>
<a href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES);?>
/w/<?php echo htmlspecialchars($_v['chrome']['workspace'], ENT_QUOTES);?>
/settings/projects/new">Add a git repository</a><?php }else{?>
Add a git repository in the workspace's settings<?php }?>. Put a folder with jobs under the root.</div>
<?php }?>
				<div class="empty" data-workspace-empty<?php if($_v['chrome']['workspacePicker']['selected'] && $_v['chrome']['workspacePicker']['selected']['projects'] > 0){?>
 hidden<?php }?>>No projects in this workspace.</div>
			</nav>
