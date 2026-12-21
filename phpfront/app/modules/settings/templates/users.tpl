{eval $data_head = $data.head}
{eval $data_head["lead"] = "User access and role management."}
{include components/page-head.tpl}

<section class="block">
	<h3>Users</h3>
	<div class="table-wrap">
	<table class="table cards">
		<thead><tr><th>User</th><th>Role</th><th>Flags</th><th>Since</th><th></th></tr></thead>
		<tbody>
{foreach $data.rows as $row}			<tr class="row-link" data-href="{row.href}">
				<td class="key nowrap"><span class="user-ref">{eval $data_avatar = $row.avatar}{include components/avatar.tpl} <a class="user-name" href="{row.href}">{row.name}</a></span></td>
				<td data-label="Role"><a class="badge{if $row.admin} signal{/if}" href="{row.roleHref}" title="What {row.role} may do">{row.role}</a></td>
				<td class="nowrap" data-label="Flags">{if $row.mcp}<span class="badge" title="MCP access">mcp</span>{/if}{if $row.reply} <span class="badge" title="Answers mentions as an agent">agent</span>{/if}{if !$row.mcp && !$row.reply}<span class="faint">none</span>{/if}</td>
				<td class="nowrap" data-label="Since" title="{row.at}">{row.ago}</td>
				<td class="actions">{eval $data_menu = $row.menu}{include components/menu.tpl}</td>
			</tr>
{/foreach}{if !$data.rows}			<tr class="empty"><td colspan="5">No users yet.</td></tr>
{/if}		</tbody>
	</table>
	</div>
</section>
{if $data.trail}{eval $data_trail = $data.trail}{include components/setup-trail.tpl}{/if}
