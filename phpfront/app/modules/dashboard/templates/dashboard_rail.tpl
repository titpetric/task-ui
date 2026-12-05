<section id="dashboard-rail" class="dash-rail" aria-label="Agents">
{foreach $data_rail.rows as $agent}{if $agent.hx}<a class="{agent.class}" href="{agent.href}" hx-get="{agent.hx}" hx-target="#dashboard-panel" hx-select="#dashboard-panel" hx-swap="outerHTML" hx-push-url="true" data-focus-id="{agent.focus}"{if $agent.selected} aria-current="true"{/if} style="--agent-color: {agent.color}"><span class="agent-dot" aria-hidden="true"></span><span class="dash-chip-name">{agent.name}</span><span class="dash-chip-count">{agent.count}</span>{if $agent.running}<span class="dash-live" title="{agent.running} working"></span>{/if}</a>
{else}<span class="dash-chip" style="--agent-color: {agent.color}"><span class="agent-dot" aria-hidden="true"></span><span class="dash-chip-name">{agent.name}</span><span class="dash-chip-count">{agent.count}</span></span>
{/if}{else}
	<p class="faint">No agents ran in the last fourteen days.</p>
{/foreach}
</section>
