<section class="block">
	<h3>What Claude did <small>{if $data_work.live}live{else}oldest first{/if}</small></h3>
{if $data_work.stats}	<div class="work-stats">{data_work.stats}</div>
{/if}{if $data_work.events}	<ol class="run-tail">
{foreach $data_work.events as $event}		<li class="run-tail-line {event.kind}{if $event.error} error{/if}">
			<span class="run-tail-kind">{event.kind}</span>
			<span class="run-tail-body">
{if $event.kind === "tool_use"}				<details><summary>{event.tool}</summary><pre>{event.input}</pre></details>
{elseif $event.kind === "tool_result"}				<pre>{event.body}</pre>
{elseif $event.kind === "text" || $event.kind === "result"}				<div class="prose">{event.prose|raw}</div>
{elseif $event.kind === "thinking"}				<details><summary class="faint">thinking</summary><pre>{event.body}</pre></details>
{elseif $event.kind === "system"}				<span class="faint">session started</span>
{else}				<span class="faint">{event.body}</span>
{/if}			</span>
		</li>
{/foreach}	</ol>
{else}	<p class="faint">{data_work.empty}</p>
{/if}
</section>
