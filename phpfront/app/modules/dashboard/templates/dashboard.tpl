<div id="dashboard" class="dashboard" data-day="{day}" data-view="{view}" data-folder="{folder}">
	<p id="dashboard-status" class="visually-hidden" aria-live="polite">{status}</p>
{eval $data_days = $days}{include dashboard_days.tpl}
{eval $data_rail = $rail}{include dashboard_rail.tpl}
	<div class="dash-split">
{eval $data_table = $table}{include dashboard_table.tpl}
{eval $data_panel = $panel}{include dashboard_user.tpl}
	</div>
</div>
