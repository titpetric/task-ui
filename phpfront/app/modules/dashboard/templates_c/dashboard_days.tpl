<?php $_v=&$this->vars;?>
<section id="dashboard-days" class="dash-days" aria-labelledby="dash-days-h">
	<div class="dash-days-head">
		<h2 id="dash-days-h">Acts by day</h2>
		<p class="dash-stats"><?php echo htmlspecialchars($_v['data_days']['total'], ENT_QUOTES);?>
 acts <span class="dash-sep">|</span> <?php if($_v['data_days']['failed']){?>
<span class="bad"><?php echo htmlspecialchars($_v['data_days']['failed'], ENT_QUOTES);?>
 failed</span><?php }else{?>
none failed<?php }?></p>
	</div>
	<svg class="dash-chart" viewBox="0 0 140 47" role="group" aria-label="Acts by day, the last fourteen days">
<?php if(!empty($_v['data_days']['bars']))foreach($_v['data_days']['bars'] as $_v['bar']){?>		<a href="<?php echo htmlspecialchars($_v['bar']['href'], ENT_QUOTES);?>
" hx-get="<?php echo htmlspecialchars($_v['bar']['hx'], ENT_QUOTES);?>
" hx-target="#dashboard" hx-select="#dashboard" hx-swap="outerHTML" hx-push-url="true" data-focus-id="<?php echo htmlspecialchars($_v['bar']['focus'], ENT_QUOTES);?>
" class="<?php echo htmlspecialchars($_v['bar']['class'], ENT_QUOTES);?>
"<?php if($_v['bar']['active']){?>
 aria-current="date"<?php }?> aria-label="<?php echo htmlspecialchars($_v['bar']['title'], ENT_QUOTES);?>
">
			<title><?php echo htmlspecialchars($_v['bar']['title'], ENT_QUOTES);?>
</title>
			<rect x="<?php echo htmlspecialchars($_v['bar']['x'], ENT_QUOTES);?>
" y="<?php echo htmlspecialchars($_v['bar']['y'], ENT_QUOTES);?>
" width="8" height="<?php echo htmlspecialchars($_v['bar']['height'], ENT_QUOTES);?>
" rx="1"></rect>
			<text x="<?php echo htmlspecialchars($_v['bar']['x'], ENT_QUOTES);?>
" y="45" text-anchor="middle"><?php echo htmlspecialchars($_v['bar']['label'], ENT_QUOTES);?>
</text>
		</a>
<?php }?>	</svg>
</section>
