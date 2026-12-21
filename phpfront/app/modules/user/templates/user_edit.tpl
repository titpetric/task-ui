{eval $data_head = $data.head}
{include components/page-head.tpl}

<div class="user-edit-layout">
{if $data.edits}<form class="user-edit-form" data-api="{data.api}" data-method="PUT" data-next="{data.next}">
{/if}	<div class="table-wrap">
		<table class="table user-edit-table">
			<tbody>
				<tr>
					<td class="user-edit-left">
						<section class="block" id="roles">
{if $data.roles.edits}							{eval $data_role = $data.roles.picker}{include components/role-picker.tpl}
{else}							<p>Role: {data.roles.role}.</p>
{/if}						</section>
{if $data.roles.edits || $data.mcp.agent || $data.roles.reply || $data.roles.default}						<section class="block" id="flags">
							<h3>Flags</h3>
{if $data.roles.edits}							<div class="field">
								<label class="check"><input type="checkbox" name="agent_reply"{if $data.roles.reply} checked{/if}> Respond to mentions as an agent</label>
								<small class="faint">A thread that mentions {data.name} starts this user's harness to answer. Requires Provide TaskUI instance MCP.</small>
							</div>
							<div class="field">
								<label class="check"><input type="checkbox" name="mcp"{if $data.mcp.agent} checked{/if}> Provide TaskUI instance MCP</label>
								<small class="faint">Lets this user hold MCP tokens and connect clients to this task-ui instance.</small>
							</div>
							<div class="field">
								<label class="check"><input type="checkbox" name="default_agent"{if $data.roles.default} checked{/if}> Default agent</label>
								<small class="faint">A thread or prompt that names no agent runs as {data.name}.</small>
							</div>
{else}							<p>{if $data.roles.reply}Answers mentions as an agent.{/if}{if $data.mcp.agent} Provides TaskUI instance MCP.{/if}{if $data.roles.default} Default agent.{/if}</p>
{/if}						</section>
{/if}					</td>
					<td class="user-edit-right">
						<section class="block" id="agent">
							<h3>Agent <small>the harness and model {data.name} runs</small></h3>
{if !$data.agent.is_agent}							<p>{data.name} is not an agent user. Enable Respond to mentions as an agent and Provide TaskUI instance MCP under Flags to set their harness, model and system prompt.</p>
{elseif $data.agent.edits}							<div class="grid-2 user-edit-pair">
								<div class="field">
									<label for="a-harness">Harness</label>
									<select id="a-harness" name="harness">
{foreach $data.agent.harnesses as $option}										<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}									</select>
									<small class="faint">The agent CLI the user's threads run.{if $data.agent.harnesses_href} <a href="{data.agent.harnesses_href}">Manage harnesses</a>.{/if}</small>
								</div>
								<div class="field">
									<label for="a-model">Model</label>
									<select id="a-model" name="model_id">
{foreach $data.agent.models as $option}										<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}									</select>
									<small class="faint">The model resource supplies the endpoint, base URL, model and key.{if $data.agent.models_href} <a href="{data.agent.models_href}">Manage models</a>.{/if}</small>
								</div>
							</div>
							<div class="field">
								<label for="a-prompt">System prompt</label>
								<small class="faint">The agent's area of responsibility, its purpose and how it reads a request.</small>
								{eval $data_markdown = $data.agent.markdown}{include components/editor.tpl}
							</div>
{else}							<p>Harness: {data.agent.harness}. Model: {data.agent.model_name}.{if $data.agent.has_prompt} A system prompt is set.{/if}</p>
{/if}						</section>
					</td>
				</tr>
			</tbody>
{if $data.edits}			<tfoot>
				<tr>
					<td colspan="2">
						<div class="form-foot">
							<a class="btn" href="{data.view}">Cancel</a>
							<button class="btn btn-primary" type="submit">Save</button>
						</div>
					</td>
				</tr>
			</tfoot>
{/if}		</table>
	</div>
{if $data.edits}</form>
{/if}{if $data.keys}	<section class="block user-ssh" id="keys">
		{eval $data_block = $data.keys.personal.block}{include components/block-head.tpl}
		{eval $data_keys = $data.keys.personal.rows}{include components/key-table.tpl}
		{eval $data_block = $data.keys.system.block}{include components/block-head.tpl}
		{eval $data_keys = $data.keys.system.rows}{include components/key-table.tpl}
{if $data.keys.dialogs}		{eval $data_wsdialogs = $data.keys.dialogs}{include components/ws-key-dialogs.tpl}
{/if}	</section>
{/if}	{eval $data_mcp = $data.mcp}{include components/mcp-access.tpl}
</div>
