{eval $data_head = $data.head}
{include components/page-head.tpl}

<section class="block" id="roles">
	<h3>Roles <small>what {data.name} is</small></h3>
{if $data.roles.edits}	<form class="form" data-api="{data.api}" data-method="PUT" data-next="{data.roles.next}">
		<div class="field">
			<label class="check"><input type="checkbox" name="admin"{if $data.roles.admin} checked{/if}> Administrative privileges (all)</label>
			<small class="faint">Every permission, for any role; the last admin keeps it.</small>
		</div>
		<div class="field">
			<label for="u-role">Role <span class="faint">without the admin flag</span></label>
			<select id="u-role" name="role">
{foreach $data.roles.options as $option}				<option value="{option}"{if $data.roles.role === $option} selected{/if}>{option}</option>
{/foreach}			</select>
		</div>
		<div class="field">
			<label class="check"><input type="checkbox" name="mcp"{if $data.roles.mcp} checked{/if}> MCP agent user</label>
			<small class="faint">A token reaches the MCP endpoint; an agent learns of work from the notes that name the user.</small>
		</div>
		<div class="field">
			<label class="check"><input type="checkbox" name="agent_reply"{if $data.roles.reply} checked{/if}> Run instance Claude when mentioned</label>
			<small class="faint">A note naming {data.name} starts the Notes agent as them; needs MCP agent user.</small>
		</div>
		<div class="field">
			<label class="check"><input type="checkbox" name="default_agent"{if $data.roles.default} checked{/if}> Default agent</label>
			<small class="faint">A prompt that names no agent starts as {data.name}.</small>
		</div>
		<div class="form-foot">
			<a class="btn" href="{data.view}">Cancel</a>
			<button class="btn btn-primary" type="submit">Save</button>
		</div>
	</form>
{else}	<p>{if $data.roles.admin}Administrative privileges (all). {/if}Role: {data.roles.role}.{if $data.roles.mcp} MCP agent user.{/if}{if $data.roles.reply} Runs instance Claude when mentioned.{/if}</p>
{/if}</section>

<section class="block" id="agent">
	<h3>Agent <small>the harness and endpoint {data.name} runs</small></h3>
{if !$data.agent.is_agent}	<p>{data.name} is not an agent user. Turn on MCP agent user and Run instance Claude in Roles to set its harness, endpoint and system prompt.</p>
{elseif $data.agent.edits}	<form class="form" data-api="{data.agent.api}" data-method="PUT" data-next="{data.agent.next}">
		<div class="field">
			<label for="a-combo">Combo</label>
			<select id="a-combo" name="combo_id">
				<option value=""{if !$data.agent.combo_id} selected{/if}>None (use the fields below)</option>
{foreach $data.agent.combos as $option}				<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}			</select>
			<small class="faint">A saved harness and model resource pair; when set it replaces the harness and endpoint fields below.{if $data.agent.models_href} <a href="{data.agent.models_href}">Manage models and combos</a>.{/if}{if $data.agent.harnesses_href} <a href="{data.agent.harnesses_href}">Manage harnesses</a>.{/if}</small>
		</div>
		<div class="field">
			<label for="a-harness">Harness</label>
			<select id="a-harness" name="harness">
{foreach $data.agent.harnesses as $option}				<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}			</select>
			<small class="faint">The agent CLI the user's threads run. This instance installs Claude Code; the Harnesses chapter covers the others.</small>
		</div>
		<div class="field">
			<label for="a-provider">Endpoint</label>
			<select id="a-provider" name="provider">
{foreach $data.agent.providers as $option}				<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}			</select>
			<small class="faint">Instance default reads the Settings integrations. A provider here overrides them for this user's runs.</small>
		</div>
		<div class="field">
			<label for="a-base">Base URL</label>
			<input id="a-base" name="base_url" value="{data.agent.base_url}" placeholder="https://openrouter.ai/api" autocomplete="off" spellcheck="false">
			<small class="faint">Empty takes the provider's own address.</small>
		</div>
		<div class="field">
			<label for="a-model">Model</label>
			<input id="a-model" name="model" value="{data.agent.model}" placeholder="deepseek/deepseek-v4.1-flash-1017" autocomplete="off" spellcheck="false">
			<small class="faint">Empty takes the provider's default.</small>
		</div>
		<div class="field">
			<label for="a-key">API key</label>
			<input id="a-key" name="api_key" type="password" autocomplete="new-password" placeholder="Leave empty to keep the current key">
			<small class="faint">Stored encrypted for this user and sent to the endpoint as its token.</small>
		</div>
		<div class="field">
			<label class="check"><input type="checkbox" name="clear_key"> Remove the stored key</label>
		</div>
		<div class="field">
			<label for="a-prompt">System prompt</label>
			<small class="faint">The agent's area of responsibility, its purpose and how it reads a request.</small>
			{eval $data_markdown = $data.agent.markdown}{include components/editor.tpl}
		</div>
		<div class="form-foot">
			<a class="btn" href="{data.view}">Cancel</a>
			<button class="btn btn-primary" type="submit">Save</button>
		</div>
	</form>
{else}	<p>Harness: {data.agent.harness}. Endpoint: {data.agent.provider}.{if $data.agent.has_prompt} A system prompt is set.{/if}</p>
{/if}</section>

<section class="block" id="folders">
	<h3>Folders <small>what {data.name} can see</small></h3>
{if $data.folders.edits}	<form class="form" data-api="{data.api}" data-method="PUT" data-next="{data.folders.next}">
{eval $data_pick = $data.folders.pick}{include components/folder-pick.tpl}		<div class="form-foot">
			<a class="btn" href="{data.view}">Cancel</a>
			<button class="btn btn-primary" type="submit">Save</button>
		</div>
	</form>
{elseif $data.folders.list}	<p>{foreach $data.folders.list as $index => $folder}{if $index}, {/if}<span class="mono">{folder}</span>{/foreach}</p>
{else}	<p>All folders.</p>
{/if}</section>

<section class="block" id="permissions">
	<h3>Permissions <small>{data.name}'s own rules, before the role's</small></h3>
	<p>Role: {if $data.permissions.links}<a href="{base}/settings/permissions#role-{data.permissions.role}">{data.permissions.role}</a>{else}{data.permissions.role}{/if}.{if $data.permissions.fixed} Admins can do everything; this can't change.{/if}</p>
{if $data.permissions.matrix}	<p>An allow or a deny here is {data.name}'s own and decides the rule for them. Inherit, the empty box, leaves it to the role's rules, where a deny denies the action even where another rule allows it. The mark after each box shows the result.</p>
{eval $data_matrix = $data.permissions.matrix}{include components/matrix.tpl}
{/if}</section>
{if $data.keys}{eval $data_user_keys = $data.keys}{include components/user-keys.tpl}{/if}
{eval $data_mcp = $data.mcp}{include components/mcp-access.tpl}
