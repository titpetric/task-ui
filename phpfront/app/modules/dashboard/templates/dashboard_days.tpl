<section id="dashboard-days" class="dash-days" aria-labelledby="dash-days-h">
	<div class="dash-days-head">
		<h2 id="dash-days-h">Acts by day</h2>
		<p class="dash-stats">{data_days.total} acts <span class="dash-sep">|</span> {if $data_days.failed}<span class="bad">{data_days.failed} failed</span>{else}none failed{/if}</p>
	</div>
	<svg class="dash-chart" viewBox="0 0 140 47" role="group" aria-label="Acts by day, the last fourteen days">
{foreach $data_days.bars as $bar}		<a href="{bar.href}" hx-get="{bar.hx}" hx-target="#dashboard" hx-select="#dashboard" hx-swap="outerHTML" hx-push-url="true" data-focus-id="{bar.focus}" class="{bar.class}"{if $bar.active} aria-current="date"{/if} aria-label="{bar.title}">
			<title>{bar.title}</title>
			<rect x="{bar.x}" y="{bar.y}" width="8" height="{bar.height}" rx="1"></rect>
			<text x="{bar.x}" y="45" text-anchor="middle">{bar.label}</text>
		</a>
{/foreach}	</svg>
</section>
