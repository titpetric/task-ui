{if $data.show}{if $data.has}
<ul class="askbar-hits">{foreach $data.hits as $hit}
	<li><a href="{data.action}?q={data.query}"><span class="mono askbar-path">{hit.path}:{hit.line}</span><span class="askbar-snippet">{hit.snippet}</span></a></li>
{/foreach}</ul>
<a class="askbar-all" href="{data.action}?q={data.query}">All results</a>
{else}
<p class="askbar-none">{data.none}</p>
{/if}{/if}
