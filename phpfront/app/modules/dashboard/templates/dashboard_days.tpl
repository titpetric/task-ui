<section id="dashboard-days" class="dash-days" aria-labelledby="dash-days-h">
	<div class="dash-days-head">
		<h2 id="dash-days-h">Acts by day</h2>
		<p class="dash-stats">{data_days.total} acts <span class="dash-sep">|</span> {if $data_days.failed}<span class="bad">{data_days.failed} failed</span>{else}none failed{/if}</p>
	</div>
	<div class="dash-chart" role="group" aria-label="Acts by day, the last fourteen days">
{foreach $data_days.bars as $bar}		<a href="{bar.href}" hx-get="{bar.hx}" hx-target="#dashboard" hx-select="#dashboard" hx-swap="outerHTML" hx-push-url="true" data-focus-id="{bar.focus}" class="{bar.class}" title="{bar.title}"{if $bar.active} aria-current="date"{/if} aria-label="{bar.title}"><svg viewBox="0 0 8 34" preserveAspectRatio="none" aria-hidden="true" focusable="false"><rect x="0" y="{bar.y}" width="8" height="{bar.height}" rx="1"></rect></svg><span class="dash-day-label">{bar.label}</span></a>
{/foreach}	</div>
</section>
