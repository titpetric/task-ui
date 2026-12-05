<?php $_v=&$this->vars;?>
<div id="dashboard-panel" class="<?php echo htmlspecialchars($_v['data_panel']['class'], ENT_QUOTES);?>
" aria-live="polite">
<?php if($_v['data_panel']['empty']){?>

	<p class="faint"><?php echo htmlspecialchars($_v['data_panel']['hint'], ENT_QUOTES);?>
</p>
<?php }else{?>

	<div class="dash-panel-head">
		<h3><span class="agent-dot" style="--agent-color: <?php echo htmlspecialchars($_v['data_panel']['color'], ENT_QUOTES);?>
" aria-hidden="true"></span><?php $_v['data_user'] = $_v['data_panel']['who'];?>
<span class="user-ref"><?php if($_v['data_user']['href']){?>
<a class="user-link" href="<?php echo htmlspecialchars($_v['data_user']['href'], ENT_QUOTES);?>
"><?php $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span></a><?php }else{ $_v['data_avatar'] = $_v['data_user'];?>
<span class="avatar sm<?php if($_v['data_avatar']['role']){?>
 role-<?php echo htmlspecialchars($_v['data_avatar']['role'], ENT_QUOTES); }?>" title="<?php echo htmlspecialchars($_v['data_avatar']['name'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_avatar']['initials'], ENT_QUOTES);?>
</span> <span class="user-name"><?php echo htmlspecialchars($_v['data_user']['name'], ENT_QUOTES);?>
</span><?php }?></span>
</h3>
		<a class="dash-close" href="<?php echo htmlspecialchars($_v['data_panel']['close_href'], ENT_QUOTES);?>
" hx-get="<?php echo htmlspecialchars($_v['data_panel']['close_hx'], ENT_QUOTES);?>
" hx-target="#dashboard-panel" hx-select="#dashboard-panel" hx-swap="outerHTML" hx-push-url="<?php echo htmlspecialchars($_v['data_panel']['close_href'], ENT_QUOTES);?>
" data-focus-id="panel-close">Close</a>
	</div>
	<dl class="dash-facts">
		<div><dt>Acts</dt><dd><?php echo htmlspecialchars($_v['data_panel']['runs'], ENT_QUOTES);?>
</dd></div>
		<div><dt>Failed</dt><dd><?php if($_v['data_panel']['failed']){?>
<span class="bad"><?php echo htmlspecialchars($_v['data_panel']['failed'], ENT_QUOTES);?>
</span><?php }else{?>
0<?php }?></dd></div>
		<div><dt>7d</dt><dd><?php echo htmlspecialchars($_v['data_panel']['week'], ENT_QUOTES);?>
</dd></div>
		<div><dt>Success</dt><dd><?php echo htmlspecialchars($_v['data_panel']['success'], ENT_QUOTES);?>
</dd></div>
		<div><dt>Last active</dt><dd><?php echo htmlspecialchars($_v['data_panel']['last'], ENT_QUOTES);?>
</dd></div>
	</dl>
	<h4>Acts on <?php echo htmlspecialchars($_v['data_panel']['day_label'], ENT_QUOTES);?>
</h4>
	<ol class="dash-acts">
<?php if(!empty($_v['data_panel']['acts']))foreach($_v['data_panel']['acts'] as $_v['act']){?>		<li data-run-id="<?php echo htmlspecialchars($_v['act']['id'], ENT_QUOTES);?>
"><time><?php echo htmlspecialchars($_v['act']['time'], ENT_QUOTES);?>
</time> <?php if($_v['act']['href']){?>
<a href="<?php echo htmlspecialchars($_v['act']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['act']['task'], ENT_QUOTES);?>
</a><?php }else{ echo htmlspecialchars($_v['act']['task'], ENT_QUOTES); }?> <span class="badge"><?php echo htmlspecialchars($_v['act']['state'], ENT_QUOTES);?>
</span> <span class="faint"><?php echo htmlspecialchars($_v['act']['place'], ENT_QUOTES);?>
</span></li>
<?php }else{?>
		<li class="faint">No acts in this day.</li>
<?php }?>	</ol>
<?php }?>
</div>
