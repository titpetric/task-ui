{eval $data_head = $data.head}
{include components/page-head.tpl}
<form class="form sidebar-form" data-api="/api/sidebar" data-method="PUT" data-next="reload" data-notice="Sidebar saved" data-sidebar novalidate>
<section class="block">
	<h3>The sidebar <small>the order it reads, and what it leaves out</small></h3>
	<div class="table-wrap">
	<table class="table sidebar-rows" data-sort-rows>
		<thead><tr><th class="num">Order</th><th>Module</th><th>Link</th><th class="num">Show in sidebar</th><th></th></tr></thead>
		<tbody>
{foreach $data.rows as $row}			<tr data-row data-href="{row.href}">
				<td class="num">
					<button type="button" class="grip" data-row-grip title="Drag to move the item, or focus it and press the up and down arrows" aria-label="Move {row.title}"><i class="ic ic-grip" aria-hidden="true"></i></button>
					<span class="mono" data-row-num>{row.number}</span>
				</td>
				<td class="key">
					<i class="ic ic-{row.icon}" aria-hidden="true"></i>
					{row.title}
				</td>
				<td class="mono"><a href="{row.link}">{row.href}</a></td>
				<td class="num">
					<label class="switch" title="{if $row.hidden}Left out of the sidebar{else}Listed in the sidebar{/if}">
						<input type="checkbox" data-row-shown="{if $row.hidden}false{else}true{/if}"{if !$row.hidden} checked{/if} aria-label="Show {row.title} in the sidebar">
						<i aria-hidden="true"></i>
					</label>
				</td>
				<td class="row-actions">
					{eval $data_menu = $row.menu}{include components/menu.tpl}
				</td>
			</tr>
{/foreach}		</tbody>
	</table>
	</div>
	<div class="form-foot">
		<span class="faint" data-sidebar-changed>No changes yet.</span>
		<a class="btn" href="{data.cancel}">Cancel</a>
		<button class="btn btn-primary" type="submit">Save</button>
	</div>
	<p class="wf-live" aria-live="polite" data-rows-live></p>
</section>
</form>
{if $data.trail}{eval $data_trail = $data.trail}{include components/setup-trail.tpl}{/if}
