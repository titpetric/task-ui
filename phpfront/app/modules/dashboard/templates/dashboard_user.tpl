<div id="dashboard-panel" class="{data_panel.class}" aria-live="polite">
{if $data_panel.empty}
	<p class="faint">{data_panel.hint}</p>
{else}
	<div class="dash-panel-head">
		<h3><span class="agent-dot" style="--agent-color: {data_panel.color}" aria-hidden="true"></span>{eval $data_user = $data_panel.who}{include components/user.tpl}</h3>
		<a class="dash-close" href="{data_panel.close_href}" hx-get="{data_panel.close_hx}" hx-target="#dashboard-panel" hx-select="#dashboard-panel" hx-swap="outerHTML" hx-push-url="{data_panel.close_href}" data-focus-id="panel-close">Close</a>
	</div>
	<dl class="dash-facts">
		<div><dt>Acts</dt><dd>{data_panel.runs}</dd></div>
		<div><dt>Failed</dt><dd>{if $data_panel.failed}<span class="bad">{data_panel.failed}</span>{else}0{/if}</dd></div>
		<div><dt>7d</dt><dd>{data_panel.week}</dd></div>
		<div><dt>Success</dt><dd>{data_panel.success}</dd></div>
		<div><dt>Last active</dt><dd>{data_panel.last}</dd></div>
	</dl>
	<h4>Acts on {data_panel.day_label}</h4>
	<ol class="dash-acts">
{foreach $data_panel.acts as $act}		<li data-run-id="{act.id}"><time>{act.time}</time> {if $act.href}<a href="{act.href}">{act.task}</a>{else}{act.task}{/if} <span class="badge">{act.state}</span> <span class="faint">{act.place}</span></li>
{else}		<li class="faint">No acts in this day.</li>
{/foreach}	</ol>
{/if}
</div>
