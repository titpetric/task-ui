<?php $_v=&$this->vars;?>
		<aside class="rail" aria-label="Recents">
			<div class="rail-inner">
				<div class="label side-label"><a href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['data']['href'], ENT_QUOTES);?>
">Recents</a></div>
				<nav class="recents" id="recents">
<?php if(!empty($_v['data']['groups']))foreach($_v['data']['groups'] as $_v['group']){?>
					<div class="recent-group"><?php echo htmlspecialchars($_v['group']['label'], ENT_QUOTES);?>
</div>
<?php if(!empty($_v['group']['entries']))foreach($_v['group']['entries'] as $_v['entry']){?>
					<a href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['entry']['href'], ENT_QUOTES);?>
" class="<?php echo htmlspecialchars($_v['entry']['className'], ENT_QUOTES);?>
" title="<?php echo htmlspecialchars($_v['entry']['title'], ENT_QUOTES);?>
">
						<?php $_v['data_avatar'] = $_v['entry']['avatar'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span>
						<span class="what"><b><?php echo htmlspecialchars($_v['entry']['name'], ENT_QUOTES);?>
</b><small><?php if($_v['entry']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['entry']['icon'], ENT_QUOTES);?>
 lead" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['entry']['place'], ENT_QUOTES); if($_v['entry']['user']){?>
 · <span class="mention">@<?php echo htmlspecialchars($_v['entry']['user'], ENT_QUOTES);?>
</span><?php }?></small></span>
						<span class="recent-side">
<?php if($_v['entry']['children']){?>
							<span class="badge" title="<?php if($_v['entry']['thread']){?>
Replies<?php }else{?>
Runs it started<?php }?>"><?php echo htmlspecialchars($_v['entry']['children'], ENT_QUOTES);?>
</span><?php } if($_v['entry']['context']){?>
							<span class="recent-ctx" title="Context read across this thread"><?php echo htmlspecialchars($_v['entry']['context'], ENT_QUOTES);?>
</span><?php }?>
						</span>
<?php if(!$_v['entry']['ended']){?>
						<i class="ic ic-<?php echo htmlspecialchars($_v['entry']['act'], ENT_QUOTES);?>
 act" aria-hidden="true"></i><?php }?>
					</a>
<?php } } if(!$_v['data']['groups']){?>

					<div class="empty">Runs started by anyone show up here.</div>
<?php }?>
					<a href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES); echo htmlspecialchars($_v['data']['href'], ENT_QUOTES);?>
" class="recent more" data-recents-more hidden><i class="ic ic-list" aria-hidden="true"></i><span class="what"><b>All runs</b><small></small></span></a>
				</nav>
			</div>
		</aside>
