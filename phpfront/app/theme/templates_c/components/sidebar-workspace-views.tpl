<?php $_v=&$this->vars; if($_v['chrome']['path'] == "/" && $_v['data']['views']){?>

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
