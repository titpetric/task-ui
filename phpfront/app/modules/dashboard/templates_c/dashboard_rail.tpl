<?php $_v=&$this->vars;?>
<section id="dashboard-rail" class="dash-rail" aria-label="Agents">
<?php if(!empty($_v['data_rail']['rows']))foreach($_v['data_rail']['rows'] as $_v['agent']){?><?php if($_v['agent']['hx']){?>
<a class="<?php echo htmlspecialchars($_v['agent']['class'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['agent']['href'], ENT_QUOTES);?>
" hx-get="<?php echo htmlspecialchars($_v['agent']['hx'], ENT_QUOTES);?>
" hx-target="#dashboard-panel" hx-select="#dashboard-panel" hx-swap="outerHTML" hx-push-url="true" data-focus-id="<?php echo htmlspecialchars($_v['agent']['focus'], ENT_QUOTES);?>
"<?php if($_v['agent']['selected']){?>
 aria-current="true"<?php }?> style="--agent-color: <?php echo htmlspecialchars($_v['agent']['color'], ENT_QUOTES);?>
"><span class="agent-dot" aria-hidden="true"></span><span class="dash-chip-name"><?php echo htmlspecialchars($_v['agent']['name'], ENT_QUOTES);?>
</span><span class="dash-chip-count"><?php echo htmlspecialchars($_v['agent']['count'], ENT_QUOTES);?>
</span><?php if($_v['agent']['running']){?>
<span class="dash-live" title="<?php echo htmlspecialchars($_v['agent']['running'], ENT_QUOTES);?>
 working"></span><?php }?></a>
<?php }else{?>
<span class="dash-chip" style="--agent-color: <?php echo htmlspecialchars($_v['agent']['color'], ENT_QUOTES);?>
"><span class="agent-dot" aria-hidden="true"></span><span class="dash-chip-name"><?php echo htmlspecialchars($_v['agent']['name'], ENT_QUOTES);?>
</span><span class="dash-chip-count"><?php echo htmlspecialchars($_v['agent']['count'], ENT_QUOTES);?>
</span></span>
<?php }?><?php }else{?>

	<p class="faint">No agents ran in the last fourteen days.</p>
<?php }?>
</section>
