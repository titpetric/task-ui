<div id="dashboard" class="dashboard" data-day="{day}" data-view="{view}" data-folder="{folder}">
	<p id="dashboard-status" class="visually-hidden" aria-live="polite">{status}</p>
	<section class="dash-card dash-overview">
{eval $data_days = $days}{include dashboard_days.tpl}
{eval $data_rail = $rail}{include dashboard_rail.tpl}
	</section>
	<div class="dash-grid">
		<section class="dash-card dash-activity">
			<div class="dash-card-head">
				<h2>Project activity</h2>
				<span>{activity.total} acts{if $activity.failed} · <b class="bad">{activity.failed} failed</b>{/if}</span>
			</div>
			<ul class="dash-jobs">
{foreach $activity.rows as $job}				<li class="dash-job">
					<a class="dash-job-name" href="{job.href}">{job.lead}</a>
					<span class="dash-job-trail">{job.trail}</span>
					<span class="dash-job-bar" title="{job.title}"><i style="width: {job.width}%"></i>{if $job.failed}<b style="width: {job.bad}%"></b>{/if}</span>
					<span class="dash-job-count" title="{job.title}">{job.runs}</span>
					<span class="badge {job.tone}">{job.state}</span>
					<span class="dash-job-ago" title="{job.stamp}">{job.ago}</span>
				</li>
{else}				<li class="faint">No runs in the window.</li>
{/foreach}			</ul>
		</section>
		<section class="dash-card dash-processes">
			<div class="dash-card-head">
				<h2>Processes</h2>
				<span>{processes.count} in flight{if $processes.killed} · <b class="bad">{processes.killed} ended</b>{/if}</span>
			</div>
			<div class="dash-scroll" data-processes-block="list">{eval $data_processes = $processes}{include process_list.tpl}</div>
		</section>
	</div>
	<details class="dash-card dash-agents"{if $panel.id} open{/if}>
		<summary>Agents, by day</summary>
		<div class="dash-split">
{eval $data_table = $table}{include dashboard_table.tpl}
{eval $data_panel = $panel}{include dashboard_user.tpl}
		</div>
	</details>
</div>
