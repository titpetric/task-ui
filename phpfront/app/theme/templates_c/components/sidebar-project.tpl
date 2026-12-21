<?php $_v=&$this->vars;?>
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
