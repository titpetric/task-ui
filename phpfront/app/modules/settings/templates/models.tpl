{eval $data_head = $data.head}
{include components/page-head.tpl}

<section class="block">
{eval $data_block = $data.resources.block}
{include components/block-head.tpl}
{if $data.resources.rows}	<div class="table-wrap">
	<table class="table">
		<thead><tr><th>Name</th><th>Provider</th><th>Base URL</th><th>Model</th><th>Key</th><th class="actions" aria-label="Actions"></th></tr></thead>
		<tbody>
{foreach $data.resources.rows as $row}			<tr>
				<td class="key">{if $row.href}<a href="{row.href}">{row.name}</a>{else}{row.name}{/if}{if $row.default} <span class="badge" title="The default model resource">default</span>{/if}</td>
				<td>{row.provider}</td>
				<td class="origin">{if $row.base_url}<span class="remote mono" title="{row.base_url}">{row.base_url}</span>{else}<span class="faint">{row.base_label}</span>{/if}</td>
				<td>{if $row.model}<span class="mono">{row.model}</span>{else}<span class="faint">{row.model_label}</span>{/if}</td>
				<td>{if $row.has_key}<span class="badge" title="An API key is stored encrypted for this resource">set</span>{else}<span class="faint">none</span>{/if}</td>
				<td class="actions">{eval $data_menu = $row.menu}{include components/menu.tpl}</td>
			</tr>
{/foreach}		</tbody>
	</table>
	</div>
{/if}</section>

<section class="block">
{eval $data_block = $data.combos.block}
{include components/block-head.tpl}
{if $data.combos.rows}	<div class="table-wrap">
	<table class="table">
		<thead><tr><th>Name</th><th>Harness</th><th>Model resource</th><th>Endpoint</th><th class="actions" aria-label="Actions"></th></tr></thead>
		<tbody>
{foreach $data.combos.rows as $row}			<tr>
				<td class="key">{if $row.href}<a href="{row.href}">{row.name}</a>{else}{row.name}{/if}{if $row.default} <span class="badge" title="The default combo">default</span>{/if}</td>
				<td>{row.harness}</td>
				<td>{if $row.resourceHref}<a href="{row.resourceHref}">{row.resource}</a>{else}{row.resource}{/if}</td>
				<td class="origin"{if $row.base_url} title="{row.base_url}"{/if}>{if $row.provider}<span class="badge">{row.provider}</span>{/if}{if $row.model} <span class="mono">{row.model}</span>{/if}{if !$row.provider && !$row.model}<span class="faint">none</span>{/if}</td>
				<td class="actions">{eval $data_menu = $row.menu}{include components/menu.tpl}</td>
			</tr>
{/foreach}		</tbody>
	</table>
	</div>
{/if}</section>
{if $data.trail}{eval $data_trail = $data.trail}{include components/setup-trail.tpl}{/if}
