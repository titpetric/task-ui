<?php $_v=&$this->vars; $_v['data_head'] = $_v['data']['head'];?>

<div class="page-head">
	<div>
		<h2><?php if($_v['data_head']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['data_head']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i> <?php }?><?php echo htmlspecialchars($_v['data_head']['title'], ENT_QUOTES); if($_v['data_head']['badge']){?>
 <span class="badge<?php if($_v['data_head']['tone']){?>
 <?php echo htmlspecialchars($_v['data_head']['tone'], ENT_QUOTES); }?>"><?php echo htmlspecialchars($_v['data_head']['badge'], ENT_QUOTES);?>
</span><?php }?><?php if(!empty($_v['data_head']['tags']))foreach($_v['data_head']['tags'] as $_v['tag']){?> <span class="badge"><?php echo htmlspecialchars($_v['tag'], ENT_QUOTES);?>
</span><?php }?><?php if($_v['data_head']['note']){?>
 <span class="term-title" title="<?php echo htmlspecialchars($_v['data_head']['note'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['data_head']['note'], ENT_QUOTES);?>
</span><?php }?></h2>
<?php if($_v['data_head']['lead'] || $_v['data_head']['leads']){?>
		<p><?php echo $_v['data_head']['lead'];?>
</p>
<?php }?><?php if($_v['data_head']['faint']){?>
		<p class="faint"><?php echo htmlspecialchars($_v['data_head']['faint'], ENT_QUOTES);?>
</p>
<?php }?>	</div>
<?php if($_v['data_head']['show']){?>
	<div class="actions"<?php if($_v['data_head']['live']){?>
 data-actions<?php }?>>
<?php if($_v['data_head']['run']){?>
		<?php $_v['data_run'] = $_v['data_head']['run'];?>
<div class="run-split">
	<button type="button" class="btn btn-primary btn-sm" data-run data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['what'], ENT_QUOTES);?>
"<?php if($_v['data_run']['args']){?>
 data-args="<?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
" title="Run with arguments after <?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
"<?php }?>><i class="ic ic-play" aria-hidden="true"></i>Run<?php if($_v['data_run']['takesArgs']){?>
...<?php }?></button>
<?php if($_v['data_run']['menu']){?>
	<details class="more-menu run-menu">
		<summary class="btn btn-primary btn-sm run-caret" aria-haspopup="menu" aria-expanded="false" title="More ways to run <?php echo htmlspecialchars($_v['data_run']['name'], ENT_QUOTES);?>
" aria-label="More ways to run <?php echo htmlspecialchars($_v['data_run']['name'], ENT_QUOTES);?>
"><i class="ic ic-down" aria-hidden="true"></i></summary>
		<div class="more-list">
			<div class="more-items" role="menu" aria-label="Run options">
<?php if($_v['data_run']['summarize']){?>
				<button type="button" class="more-item" role="menuitem" data-run data-summarize data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['what'], ENT_QUOTES);?>
"<?php if($_v['data_run']['args']){?>
 data-args="<?php echo htmlspecialchars($_v['data_run']['args'], ENT_QUOTES);?>
"<?php }?> title="Run and summarize"><i class="ic ic-summary" aria-hidden="true"></i><span>Run and summarize</span></button>
<?php }?><?php if($_v['data_run']['force']){?>
				<button type="button" class="more-item danger" role="menuitem" data-run data-force data-folder="<?php echo htmlspecialchars($_v['data_run']['folder'], ENT_QUOTES);?>
"<?php if($_v['data_run']['dir']){?>
 data-dir="<?php echo htmlspecialchars($_v['data_run']['dir'], ENT_QUOTES);?>
"<?php }?> data-job="<?php echo htmlspecialchars($_v['data_run']['job'], ENT_QUOTES);?>
" data-title="<?php echo htmlspecialchars($_v['data_run']['place'], ENT_QUOTES);?>
" title="Run out of hours, with a reason"><i class="ic ic-play" aria-hidden="true"></i><span>Run force</span></button>
<?php }?>			</div>
		</div>
	</details>
<?php }?></div>

<?php }?><?php if($_v['data_head']['buttons']['items']){?>
		<?php $_v['data_buttons'] = $_v['data_head']['buttons']; if(!empty($_v['data_buttons']['items']))foreach($_v['data_buttons']['items'] as $_v['button']){?><?php if($_v['button']['bare']){?>
	<button type="button" class="btn-icon"<?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i></button>
<?php }elseif($_v['button']['faint']){?>
	<span class="faint run-denied"><?php echo htmlspecialchars($_v['button']['faint'], ENT_QUOTES);?>
</span>
<?php }elseif($_v['button']['href']){?>
	<a class="<?php echo htmlspecialchars($_v['button']['className'], ENT_QUOTES);?>
" href="<?php echo htmlspecialchars($_v['button']['href'], ENT_QUOTES);?>
"<?php if($_v['button']['download']){?>
 download<?php }?><?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><?php if($_v['button']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['button']['label'], ENT_QUOTES);?>
</a>
<?php }else{?>
	<button type="button" class="<?php echo htmlspecialchars($_v['button']['className'], ENT_QUOTES);?>
"<?php if($_v['button']['disabled']){?>
 disabled<?php if($_v['button']['note']){?>
 title="<?php echo htmlspecialchars($_v['button']['note'], ENT_QUOTES);?>
"<?php }?><?php }?><?php if($_v['button']['attrs']){?>
 <?php echo $_v['button']['attrs']; }?>><?php if($_v['button']['icon']){?>
<i class="ic ic-<?php echo htmlspecialchars($_v['button']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><?php }?><?php echo htmlspecialchars($_v['button']['label'], ENT_QUOTES);?>
</button>
<?php }?><?php }}?><?php if($_v['data_head']['actions']){?>
		<?php $_v['data_menu'] = $_v['data_head']['actions'];?>

		<?php if(!$_v['data_menu']['empty']){?>
<details class="more-menu">
	<summary class="btn-icon" aria-haspopup="menu" aria-expanded="false" title="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
"><i class="ic ic-more" aria-hidden="true"></i></summary>
	<div class="more-list">
<?php if($_v['data_menu']['details']){?>
		<dl class="more-details">
<?php if(!empty($_v['data_menu']['details']))foreach($_v['data_menu']['details'] as $_v['detail']){?>			<dt><?php echo htmlspecialchars($_v['detail']['label'], ENT_QUOTES);?>
</dt><dd<?php if($_v['detail']['mono']){?>
 class="mono"<?php }?><?php if($_v['detail']['title']){?>
 title="<?php echo htmlspecialchars($_v['detail']['title'], ENT_QUOTES);?>
"<?php }?>><?php echo htmlspecialchars($_v['detail']['value'], ENT_QUOTES);?>
</dd>
<?php }?>		</dl>
<?php }?>		<div class="more-items" role="menu" aria-label="<?php echo htmlspecialchars($_v['data_menu']['label'], ENT_QUOTES);?>
">
<?php if(!empty($_v['data_menu']['groups']))foreach($_v['data_menu']['groups'] as $_v['index'] => $_v['group']){?><?php if($_v['index']){?>
			<hr class="more-sep">
<?php }?><?php if(!empty($_v['group']))foreach($_v['group'] as $_v['item']){?><?php if($_v['item']['href']){?>
			<a class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem" href="<?php echo htmlspecialchars($_v['item']['href'], ENT_QUOTES);?>
"<?php if($_v['item']['download']){?>
 download<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></a>
<?php }else{?>
			<button type="button" class="more-item<?php if($_v['item']['danger']){?>
 danger<?php }?>" role="menuitem"<?php if($_v['item']['disabled']){?>
 disabled<?php }?><?php if($_v['item']['attrs']){?>
 <?php echo $_v['item']['attrs']; }?>><i class="ic ic-<?php echo htmlspecialchars($_v['item']['icon'], ENT_QUOTES);?>
" aria-hidden="true"></i><span><?php echo htmlspecialchars($_v['item']['label'], ENT_QUOTES);?>
</span><?php if($_v['item']['note']){?>
<small class="faint"><?php echo htmlspecialchars($_v['item']['note'], ENT_QUOTES);?>
</small><?php }?></button>
<?php }?><?php }?><?php }?>
		</div>
	</div>
</details><?php }}?>	</div>
<?php }?></div>

<form class="form telemetry" <?php if($_v['data']['admin']){?>
data-api="/api/telemetry" data-method="PUT" data-next="<?php echo htmlspecialchars($_v['data']['next'], ENT_QUOTES);?>
"<?php }?> novalidate>
<section class="block">
	<h3>Recording <small>what a request leaves behind</small></h3>

	<?php $_v['data_switch'] = ["id" => "telemetry-enabled", "name" => "enabled", "label" => "Enabled", "checked" => $_v['data']['opts']['enabled'], "disabled" => !$_v['data']['admin']];?>
	<div class="field">
		<label class="switch-row" for="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
">
			<span class="switch">
				<input type="checkbox" id="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_switch']['name'], ENT_QUOTES);?>
" value="1" data-type="toggle"<?php if($_v['data_switch']['checked']){?>
 checked<?php }?><?php if($_v['data_switch']['disabled']){?>
 disabled<?php }?>>
				<i aria-hidden="true"></i>
			</span>
			<span><?php echo htmlspecialchars($_v['data_switch']['label'], ENT_QUOTES);?>
</span>
		</label>
	</div>


	<div class="field">
		<label for="telemetry-service">Service name <span class="faint">on every trace, and in the dashboard's heading</span></label>
		<input type="text" id="telemetry-service" name="service_name" value="<?php echo htmlspecialchars($_v['data']['opts']['service_name'], ENT_QUOTES);?>
"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>>
	</div>

	<div class="row">
		<div class="field">
			<label for="telemetry-rate">Sample rate <span class="faint">percent of requests traced</span></label>
			<input type="number" id="telemetry-rate" name="sample_rate" min="0" max="100" step="1" value="<?php echo htmlspecialchars($_v['data']['rate'], ENT_QUOTES);?>
" data-type="int"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>>
		</div>
		<div class="field">
			<label for="telemetry-ring">Retained traces <span class="faint">the oldest go first</span></label>
			<input type="number" id="telemetry-ring" name="ring_buffer_size" min="1" step="1" value="<?php echo htmlspecialchars($_v['data']['opts']['ring_buffer_size'], ENT_QUOTES);?>
" data-type="int"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>>
		</div>
	</div>

	<div class="row">
		<div class="field">
			<label for="telemetry-top">Top requests <span class="faint">groups the statistics keep</span></label>
			<input type="number" id="telemetry-top" name="top_requests" min="1" step="1" value="<?php echo htmlspecialchars($_v['data']['opts']['top_requests'], ENT_QUOTES);?>
" data-type="int"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>>
		</div>
		<div class="field">
			<label for="telemetry-spans">Spans per trace <span class="faint">the rest are counted, not kept; 0 is no cap</span></label>
			<input type="number" id="telemetry-spans" name="max_spans_per_trace" min="0" step="1" value="<?php echo htmlspecialchars($_v['data']['opts']['max_spans_per_trace'], ENT_QUOTES);?>
" data-type="int"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>>
		</div>
	</div>

	<div class="field">
		<label for="telemetry-debug-min">Shortest debug span <span class="faint">a span marked as detail is dropped under this, and counted; <code>0</code> keeps every one</span></label>
		<input type="text" id="telemetry-debug-min" name="debug_span_min_duration" value="<?php echo htmlspecialchars($_v['data']['opts']['debug_span_min_duration'], ENT_QUOTES);?>
"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>>
	</div>

	<div class="field">
		<label for="telemetry-ignore">Ignored paths <span class="faint">one per line; an entry ending in <code>/*</code> matches by prefix</span></label>
		<textarea id="telemetry-ignore" name="ignore_paths" rows="4"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>><?php echo htmlspecialchars($_v['data']['ignore'], ENT_QUOTES);?>
</textarea>
	</div>
</section>

<section class="block">
	<h3>The dashboard <small>how the live view reads, and who may open it</small></h3>

	<?php $_v['data_switch'] = ["id" => "telemetry-stream", "name" => "live_stream", "label" => "Live stream", "checked" => $_v['data']['opts']['live_stream'], "disabled" => !$_v['data']['admin']];?>
	<div class="field">
		<label class="switch-row" for="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
">
			<span class="switch">
				<input type="checkbox" id="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_switch']['name'], ENT_QUOTES);?>
" value="1" data-type="toggle"<?php if($_v['data_switch']['checked']){?>
 checked<?php }?><?php if($_v['data_switch']['disabled']){?>
 disabled<?php }?>>
				<i aria-hidden="true"></i>
			</span>
			<span><?php echo htmlspecialchars($_v['data_switch']['label'], ENT_QUOTES);?>
</span>
		</label>
	</div>


	<div class="field">
		<label for="telemetry-refresh">Refresh interval <span class="faint">seconds, where the browser cannot stream; 0 never reloads</span></label>
		<input type="number" id="telemetry-refresh" name="refresh_interval" min="0" step="1" value="<?php echo htmlspecialchars($_v['data']['opts']['refresh_interval'], ENT_QUOTES);?>
" data-type="int"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>>
	</div>

	<div class="field">
		<label for="telemetry-networks">Allowed networks <span class="faint">CIDR ranges, one per line; empty is every network</span></label>
		<textarea id="telemetry-networks" name="allowed_networks" rows="3"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>><?php echo htmlspecialchars($_v['data']['networks'], ENT_QUOTES);?>
</textarea>
	</div>

	<div class="field">
		<label for="telemetry-path">Path <span class="faint">where the dashboard is mounted, from the next restart</span></label>
		<input type="text" id="telemetry-path" name="path" value="<?php echo htmlspecialchars($_v['data']['opts']['option_path'], ENT_QUOTES);?>
"<?php if(!$_v['data']['admin']){?>
 disabled<?php }?>>
		<p class="faint"><code><?php echo htmlspecialchars($_v['data']['path'], ENT_QUOTES);?>
</code></p>
	</div>
</section>

<section class="block">
	<h3>What a trace holds <small>beside the spans</small></h3>

	<?php $_v['data_switch'] = ["id" => "telemetry-logs", "name" => "capture_logs", "label" => "Capture logs", "checked" => $_v['data']['opts']['capture_logs'], "disabled" => !$_v['data']['admin']];?>
	<div class="field">
		<label class="switch-row" for="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
">
			<span class="switch">
				<input type="checkbox" id="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_switch']['name'], ENT_QUOTES);?>
" value="1" data-type="toggle"<?php if($_v['data_switch']['checked']){?>
 checked<?php }?><?php if($_v['data_switch']['disabled']){?>
 disabled<?php }?>>
				<i aria-hidden="true"></i>
			</span>
			<span><?php echo htmlspecialchars($_v['data_switch']['label'], ENT_QUOTES);?>
</span>
		</label>
	</div>


	<?php $_v['data_switch'] = ["id" => "telemetry-memory", "name" => "track_memory_use", "label" => "Track memory use", "checked" => $_v['data']['opts']['track_memory_use'], "disabled" => !$_v['data']['admin']];?>
	<div class="field">
		<label class="switch-row" for="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
">
			<span class="switch">
				<input type="checkbox" id="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_switch']['name'], ENT_QUOTES);?>
" value="1" data-type="toggle"<?php if($_v['data_switch']['checked']){?>
 checked<?php }?><?php if($_v['data_switch']['disabled']){?>
 disabled<?php }?>>
				<i aria-hidden="true"></i>
			</span>
			<span><?php echo htmlspecialchars($_v['data_switch']['label'], ENT_QUOTES);?>
</span>
		</label>
	</div>


	<?php $_v['data_switch'] = ["id" => "telemetry-request-id", "name" => "trust_request_id", "label" => "Trust Request-Id", "checked" => $_v['data']['opts']['trust_request_id'], "disabled" => !$_v['data']['admin']];?>
	<div class="field">
		<label class="switch-row" for="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
">
			<span class="switch">
				<input type="checkbox" id="<?php echo htmlspecialchars($_v['data_switch']['id'], ENT_QUOTES);?>
" name="<?php echo htmlspecialchars($_v['data_switch']['name'], ENT_QUOTES);?>
" value="1" data-type="toggle"<?php if($_v['data_switch']['checked']){?>
 checked<?php }?><?php if($_v['data_switch']['disabled']){?>
 disabled<?php }?>>
				<i aria-hidden="true"></i>
			</span>
			<span><?php echo htmlspecialchars($_v['data_switch']['label'], ENT_QUOTES);?>
</span>
		</label>
	</div>

<?php if($_v['data']['admin']){?>
	<div class="form-foot">
		<p class="faint">Saving anything but Enabled starts an empty buffer: the traces recorded so far go.</p>
		<a class="btn" href="<?php echo htmlspecialchars($_v['base'], ENT_QUOTES);?>
/settings">Cancel</a>
		<button class="btn btn-primary" type="submit">Save</button>
	</div>
<?php }?></section>
</form>
<?php if($_v['data']['trail']){ $_v['data_trail'] = $_v['data']['trail'];?>
<nav class="setup-trail" aria-label="Setup steps">
<?php if($_v['data_trail']['previous']){?>
	<a class="btn btn-sm" href="<?php echo htmlspecialchars($_v['data_trail']['previous']['href'], ENT_QUOTES);?>
" rel="prev"><i class="ic ic-chev back" aria-hidden="true"></i>Previous: <?php echo htmlspecialchars($_v['data_trail']['previous']['name'], ENT_QUOTES);?>
</a>
<?php }?>	<ol class="steps">
<?php if(!empty($_v['data_trail']['steps']))foreach($_v['data_trail']['steps'] as $_v['step']){?>		<li><?php if($_v['step']['current']){?>
<b aria-current="step"><?php echo htmlspecialchars($_v['step']['name'], ENT_QUOTES);?>
</b><?php }else{?>
<a href="<?php echo htmlspecialchars($_v['step']['href'], ENT_QUOTES);?>
"><?php echo htmlspecialchars($_v['step']['name'], ENT_QUOTES);?>
</a><?php }?></li>
<?php }?>	</ol>
<?php if($_v['data_trail']['next']){?>
	<a class="btn btn-sm" href="<?php echo htmlspecialchars($_v['data_trail']['next']['href'], ENT_QUOTES);?>
" rel="next">Next: <?php echo htmlspecialchars($_v['data_trail']['next']['name'], ENT_QUOTES);?>
<i class="ic ic-chev" aria-hidden="true"></i></a>
<?php }?></nav>
<?php }?>
