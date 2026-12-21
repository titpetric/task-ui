{eval $data_head = $data.head}
{eval $data_head["lead"] = "Role, agent and SSH keys."}
{include components/page-head.tpl}

<div class="user-edit-layout">
{if $data.edits}<form class="user-edit-form" data-api="{data.api}" data-method="PUT" data-next="{data.next}">
{/if}	<article class="user-edit-article">
		<section class="block" id="roles">
			<h3>Role and flags</h3>
{if $data.roles.edits}			{eval $data_role = $data.roles.picker}{include components/role-picker.tpl}
{else}			<p>Role: {data.roles.role}.</p>
{/if}			<h4 id="flags">Flags</h4>
{if $data.roles.edits}			<div class="field">
				<label class="check"><input type="checkbox" name="agent_reply"{if $data.roles.reply} checked{/if}> Respond to mentions as an agent</label>
				<small class="faint">Starts this user's harness when a thread mentions them.</small>
			</div>
			<div class="field">
				<label class="check"><input type="checkbox" name="mcp"{if $data.roles.mcp} checked{/if}> Provide TaskUI instance MCP</label>
				<small class="faint">Allows MCP clients to connect as this user.</small>
			</div>
			<div class="field">
				<label class="check"><input type="checkbox" name="default_agent"{if $data.roles.default} checked{/if}> Default agent</label>
				<small class="faint">Runs when a thread or prompt names no agent.</small>
			</div>
{else}			<p>{if $data.roles.reply}Answers mentions as an agent.{/if}{if $data.roles.mcp} Provides TaskUI instance MCP.{/if}{if $data.roles.default} Default agent.{/if}</p>
{/if}		</section>
{if $data.agent.is_agent}		<section class="block" id="agent">
			<h3>Agent</h3>
{if $data.agent.edits}			<div class="grid-2 user-edit-pair">
				<div class="field">
					<label for="a-harness">Harness</label>
					<select id="a-harness" name="harness">
{foreach $data.agent.harnesses as $option}						<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}					</select>
{if $data.agent.harnesses_href}					<small class="faint"><a href="{data.agent.harnesses_href}">Manage harnesses</a></small>
{/if}				</div>
				<div class="field">
					<label for="a-model">Model</label>
					<select id="a-model" name="model_id">
{foreach $data.agent.models as $option}						<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}					</select>
{if $data.agent.models_href}					<small class="faint"><a href="{data.agent.models_href}">Manage models</a></small>
{/if}				</div>
			</div>
			<div class="field">
				<label for="a-prompt">System prompt</label>
				{eval $data_markdown = $data.agent.markdown}{include components/editor.tpl}
			</div>
{else}			<p>Harness: {data.agent.harness}. Model: {data.agent.model_name}.{if $data.agent.has_prompt} A system prompt is set.{/if}</p>
{/if}		</section>
{/if}{if $data.edits}		<footer class="user-edit-foot">
			<div class="form-foot">
				<a class="btn" href="{data.view}">Cancel</a>
				<button class="btn btn-primary" type="submit">Save</button>
			</div>
		</footer>
{/if}	</article>
{if $data.edits}</form>
{/if}{if $data.keys}	<section class="block user-ssh" id="keys">
		{eval $data_block = $data.keys.personal.block}{include components/block-head.tpl}
		{eval $data_keys = $data.keys.personal.rows}{include components/key-table.tpl}
		{eval $data_block = $data.keys.system.block}{include components/block-head.tpl}
		{eval $data_keys = $data.keys.system.rows}{include components/key-table.tpl}
{if $data.keys.dialogs}		{eval $data_wsdialogs = $data.keys.dialogs}{include components/ws-key-dialogs.tpl}
{/if}	</section>
{/if}</div>
