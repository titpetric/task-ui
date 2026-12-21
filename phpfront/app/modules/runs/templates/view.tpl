<div id="runs-view">
{eval $data_filters = $data.filters}{include components/filters.tpl}
{if $data.form.from}<p class="filters-window">Runs from {data.form.from} to {data.form.to}, as the server's clock says. <a href="{data.clear}">Clear the window</a></p>{/if}

{if $data.activity}<section class="block" data-fold="runs-activity">
	<h3>{eval $data_fold = $data.fold}{include components/fold.tpl} <small>in the server's time zone</small></h3>
	<div class="fold-body" id="runs-activity">
{eval $data_chart = $data.activity}
{include components/chart.tpl}
	</div>
</section>
{/if}
{if $data.tooling}<section class="block" data-fold="runs-tooling">
	<h3>{eval $data_fold = $data.toolFold}{include components/fold.tpl} <small>what the tools inside the runs spent their time on</small></h3>
	<div class="fold-body" id="runs-tooling">
{eval $data_tooling = $data.tooling}
{include components/tooling.tpl}
	</div>
</section>
{/if}
<section class="block" data-sse="runs">
	<h3>Runs <small>newest first</small></h3>
	<div class="table-wrap">
	<table class="table cards">
		<thead><tr><th>Started</th><th>Workspace</th><th>Job</th><th>By</th><th>Duration</th><th>Result</th><th></th></tr></thead>
		<tbody data-runs-table{if $data.summarize} data-summarize{/if}>
{foreach $data.rows as $row}			<tr data-run-id="{row.id}">
				<td class="nowrap" data-label="Started" title="{row.stamp}">{row.ago}</td>
				<td data-label="Workspace">{if $row.folderHref}<a href="{base}{row.folderHref}">{row.place}</a>{else}{row.place}{/if}</td>
				<td class="key">{if $row.jobHref}<a href="{base}{row.jobHref}">{row.job}</a>{else}{row.job}{/if}</td>
				<td data-label="By"><span class="who-ran">{eval $data_user = $row.who.user}{include components/user.tpl}{if $row.who.scheduled} <span class="badge">scheduled</span>{/if}{if $row.who.reason} <span class="badge bad" title="{row.who.reason}">out of hours</span>{elseif $row.who.forced} <span class="badge signal">forced</span>{/if}</span></td>
				<td class="nowrap" data-label="Took" data-took data-started="{row.started}">{row.duration}</td>
				<td data-label="Result" data-result>{eval $data_state = $row.state}{include components/state.tpl}{if $row.message} <span class="faint">{row.message}</span>{/if}{if $row.title} <span class="term-title" title="{row.title}">{row.title}</span>{/if}{if $row.watching} <span class="faint">{row.watching} watching</span>{/if}</td>
				<td class="actions" data-actions>
					<a class="btn btn-sm" href="{base}/runs/{row.id}" data-attach="{row.id}">{row.attach}</a>
{eval $data_menu = $row.menu}
{include components/menu.tpl}
				</td>
			</tr>
{else}			<tr class="empty"><td colspan="7">No runs match. Run a job from its folder and it appears here.</td></tr>
{/foreach}		</tbody>
	</table>
	</div>
{eval $data_pager = $data.pager}
{include components/pager.tpl}
</section>
</div>
