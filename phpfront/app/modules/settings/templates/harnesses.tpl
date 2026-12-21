{eval $data_head = $data.head}
{include components/page-head.tpl}

<section class="block">
{eval $data_block = $data.block}
{include components/block-head.tpl}
{if $data.rows}	<div class="table-wrap">
	<table class="table">
		<thead><tr><th>Name</th><th>Command</th><th>Arguments</th><th>Install</th><th class="actions" aria-label="Actions"></th></tr></thead>
		<tbody>
{foreach $data.rows as $row}			<tr{if !$row.enabled} class="disabled"{/if}>
				<td class="key">{if $row.href}<a href="{row.href}">{row.name}</a>{else}{row.name}{/if} <span class="faint mono">{row.id}</span>{if !$row.enabled} <span class="badge">disabled</span>{/if}{if $row.description}<br><small class="faint">{row.description}</small>{/if}</td>
				<td><span class="mono">{row.command}</span></td>
				<td class="desc"><span class="mono">{row.args}</span></td>
				<td class="origin">{if $row.install}<span class="remote mono" title="{row.install}">{row.install}</span>{else}<span class="faint">none</span>{/if}</td>
				<td class="actions">{eval $data_menu = $row.menu}{include components/menu.tpl}</td>
			</tr>
{/foreach}		</tbody>
	</table>
	</div>
{/if}</section>
