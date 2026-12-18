{eval $data_head = $data.head}
{include components/page-head.tpl}
{if $data.defaults}{eval $defaults = $data.defaults}
<section class="block" id="defaults">
	<h3>Defaults <small class="mono-break">only affects you</small></h3>
	<form class="form" data-api="{defaults.api}" data-method="PUT" data-next="reload" data-notice="Settings saved">
		<div class="field">
			<label for="us-workspace">Workspace</label>
			<select id="us-workspace" name="workspace">
{foreach $defaults.spaces as $option}				<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}			</select>
			<small class="faint">The workspace the main pages open on when you next come back.</small>
		</div>
		<div class="field">
			<label for="us-agent">Agent</label>
			<select id="us-agent" name="default_agent">
				<option value=""{if $defaults.none} selected{/if}>None</option>
{foreach $defaults.agents as $option}				<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}			</select>
			<small class="faint">The user a new prompt starts as.</small>
		</div>
		<div class="field">
			<label for="us-place">Folder</label>
			<select id="us-place" name="default_place">
				<option value=""{if $defaults.root} selected{/if}>The root</option>
{foreach $defaults.places as $option}				<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}			</select>
			<small class="faint">The folder a new prompt asks in.</small>
		</div>
		<div class="field">
			<label for="us-template">System prompt</label>
			<textarea id="us-template" name="system_template" rows="4" placeholder="Extra instructions every run you start carries.">{defaults.system_template}</textarea>
			<small class="faint">Text every Claude run you start appends after the workspace's AGENTS.md.</small>
		</div>
		<div class="field">
			<label for="us-git-name">Git author name</label>
			<input id="us-git-name" name="git_author_name" value="{defaults.git_author_name}" autocomplete="name">
			<small class="faint">The name the commits your runs make carry.</small>
		</div>
		<div class="field">
			<label for="us-git-email">Git author email</label>
			<input id="us-git-email" name="git_author_email" type="email" value="{defaults.git_author_email}" autocomplete="email">
			<small class="faint">The email the commits your runs make carry.</small>
		</div>
		<div class="form-foot">
			<button class="btn btn-primary" type="submit">Save</button>
		</div>
	</form>
</section>
{/if}{if $data.sidebar}{eval $sidebar = $data.sidebar}
<form class="form sidebar-form" data-api="/api/sidebar" data-method="PUT" data-next="reload" data-notice="Sidebar saved" data-sidebar novalidate>
<section class="block" id="sidebar">
	<h3>The sidebar <small class="mono-break">only affects you</small></h3>
	<div class="table-wrap">
	<table class="table sidebar-rows" data-sort-rows>
		<thead><tr><th class="num">Order</th><th>Module</th><th>Link</th><th class="num">Show in sidebar</th><th></th></tr></thead>
		<tbody>
{foreach $sidebar.rows as $row}			<tr data-row data-href="{row.href}">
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
		<button class="btn btn-primary" type="submit">Save</button>
	</div>
	<p class="wf-live" aria-live="polite" data-rows-live></p>
</section>
</form>
{/if}{if $data.keys}{eval $keys = $data.keys}
<section class="block user-ssh" id="keys">
{eval $data_block = $keys.block}{include components/block-head.tpl}
{eval $data_keys = $keys.rows}{include components/key-table.tpl}
</section>
<section class="block user-ssh" id="granted">
{eval $data_block = $keys.linked}{include components/block-head.tpl}
{eval $data_keys = $keys.granted}{include components/key-table.tpl}
</section>
{if $keys.dialogs}{eval $data_wsdialogs = $keys.dialogs}{include components/ws-key-dialogs.tpl}{/if}
{/if}
