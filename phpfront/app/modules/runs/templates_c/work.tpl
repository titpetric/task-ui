<?php $_v=&$this->vars;?>
<section class="block">
	<h3>What Claude did <small><?php if($_v['data_work']['live']){?>
live<?php }else{?>
oldest first<?php }?></small></h3>
<?php if($_v['data_work']['stats']){?>
	<div class="work-stats"><?php echo htmlspecialchars($_v['data_work']['stats'], ENT_QUOTES);?>
</div>
<?php }?><?php if($_v['data_work']['events']){?>
	<ol class="run-tail">
<?php if(!empty($_v['data_work']['events']))foreach($_v['data_work']['events'] as $_v['event']){?>		<li class="run-tail-line <?php echo htmlspecialchars($_v['event']['kind'], ENT_QUOTES); if($_v['event']['error']){?>
 error<?php }?>">
			<span class="run-tail-kind"><?php echo htmlspecialchars($_v['event']['kind'], ENT_QUOTES);?>
</span>
			<span class="run-tail-body">
<?php if($_v['event']['kind'] === "tool_use"){?>
				<details><summary><?php echo htmlspecialchars($_v['event']['tool'], ENT_QUOTES);?>
</summary><pre><?php echo htmlspecialchars($_v['event']['input'], ENT_QUOTES);?>
</pre></details>
<?php }elseif($_v['event']['kind'] === "tool_result"){?>
				<pre><?php echo htmlspecialchars($_v['event']['body'], ENT_QUOTES);?>
</pre>
<?php }elseif($_v['event']['kind'] === "text" || $_v['event']['kind'] === "result"){?>
				<div class="prose"><?php echo $_v['event']['prose'];?>
</div>
<?php }elseif($_v['event']['kind'] === "thinking"){?>
				<details><summary class="faint">thinking</summary><pre><?php echo htmlspecialchars($_v['event']['body'], ENT_QUOTES);?>
</pre></details>
<?php }elseif($_v['event']['kind'] === "system"){?>
				<span class="faint">session started</span>
<?php }else{?>
				<span class="faint"><?php echo htmlspecialchars($_v['event']['body'], ENT_QUOTES);?>
</span>
<?php }?>			</span>
		</li>
<?php }?>	</ol>
<?php }else{?>
	<p class="faint"><?php echo htmlspecialchars($_v['data_work']['empty'], ENT_QUOTES);?>
</p>
<?php }?>
</section>
