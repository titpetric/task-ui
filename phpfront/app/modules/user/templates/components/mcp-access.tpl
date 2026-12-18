<section class="block mcp-access" id="mcp">
	<h3>MCP access <small>MCP agent user and tokens</small></h3>
{if $data_mcp.edits}	<form class="form mcp-switch" data-api="{data_mcp.user_api}" data-method="PUT" data-next="{data_mcp.next}">
		<div class="field">
			<label class="check"><input type="checkbox" name="mcp"{if $data_mcp.agent} checked{/if}> MCP agent user</label>
			<small class="faint">Allows this user to hold MCP tokens and to answer mentions as an agent.</small>
		</div>
		<div class="form-foot">
			<button class="btn btn-primary btn-sm" type="submit">Save</button>
		</div>
	</form>
{else}	<p>{if $data_mcp.agent}MCP agent user is enabled.{else}MCP agent user is disabled.{/if}</p>
{/if}	<div class="mcp-tokens">
{if !$data_mcp.agent}		<p class="faint">Tokens need MCP agent user, enabled above.</p>
{elseif $data_mcp.manage}		<div class="mcp-token-tools" data-before-reveal>
			<form class="inline" data-api="{data_mcp.api}" data-method="POST" data-reveal="#mcp-token"><button class="btn btn-primary btn-sm" type="submit"><i class="ic ic-plus" aria-hidden="true"></i>New token</button></form>
			<span class="faint">One token per client; each lasts 30 days and is shown once.</span>
		</div>
{else}		<p class="faint">Making a token needs Allow Edits on Users.</p>
{/if}{if $data_mcp.on}		<div class="table-wrap" data-before-reveal>
		<table class="table cards">
			<thead><tr><th>Token</th><th>Created</th><th>Expires</th><th>Last used</th><th></th></tr></thead>
			<tbody>
{foreach $data_mcp.tokens as $token}				<tr>
					<td class="key nowrap" data-label="Token">{token.name}</td>
					<td class="nowrap" data-label="Created" title="{token.createdAt}">{token.created}</td>
					<td class="nowrap" data-label="Expires">{if $token.expires}<span class="badge{if $token.tone} {token.tone}{/if}" title="{token.expiresAt}">{if $token.expired}expired {/if}{token.expiresAt}</span>{else}<span class="faint">never: a token from <code>task-ui token</code></span>{/if}</td>
					<td class="nowrap" data-label="Last used"{if $token.used} title="{token.usedAt}"{/if}>{if $token.used}{token.usedAgo}{else}<span class="faint">never</span>{/if}</td>
					<td class="actions">{if $data_mcp.manage}<button type="button" class="btn-icon danger" data-delete="{token.delete}" data-confirm="Delete the MCP token {token.name} of {data_mcp.name}? Whatever client holds it stops working right away. The other tokens keep working." data-confirm-ok="Delete" data-next="reload" title="Delete the token {token.name}" aria-label="Delete the token {token.name}"><i class="ic ic-trash" aria-hidden="true"></i></button>{/if}</td>
				</tr>
{/foreach}			</tbody>
		</table>
		</div>
{elseif $data_mcp.agent}		<p class="faint" data-before-reveal>{data_mcp.name} holds no MCP token.</p>
{/if}	</div>
	<div id="mcp-token" class="mcp-token" hidden>
		<div class="alert">Copy the token now; you won't see it again. <b data-fill="{data_mcp.named}"></b> works until <b data-fill="{data_mcp.until}"></b>. Make another here, or delete this one, whenever you like.</div>
		<dl class="copy-list">
			<dt>Token</dt>
			<dd><span class="copyable"><code data-fill="{data_mcp.fill}"></code><button type="button" class="btn-icon" data-copy="" data-fill="{data_mcp.fill}" title="Copy the token" aria-label="Copy the token"><i class="ic ic-copy" aria-hidden="true"></i></button></span></dd>
			<dt>Claude Code</dt>
			<dd><span class="copyable"><code data-fill="{data_mcp.add}"></code><button type="button" class="btn-icon" data-copy="" data-fill="{data_mcp.add}" title="Copy the claude mcp add command" aria-label="Copy the claude mcp add command"><i class="ic ic-copy" aria-hidden="true"></i></button></span></dd>
			<dt>MCP settings</dt>
			<dd><span class="copyable"><code data-fill="{data_mcp.settings}"></code><button type="button" class="btn-icon" data-copy="" data-fill="{data_mcp.settings}" title="Copy the MCP settings" aria-label="Copy the MCP settings"><i class="ic ic-copy" aria-hidden="true"></i></button></span></dd>
		</dl>
		<a class="btn btn-sm" href="{base}{data_mcp.done}">Done</a>
	</div>
</section>
