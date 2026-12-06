{eval $data_head = $data.head}
{include components/page-head.tpl}
<section class="block">
{eval $data_block = $data.question}
{include components/block-head.tpl}
	<form class="form ask-form" method="get" action="{data.action}">
		<div class="field">
			<label for="ask-q">Question</label>
			<input type="text" id="ask-q" name="q" value="{data.q}" placeholder="How is a workspace deployed?" autofocus spellcheck="false">
			<small class="faint">{data.note}</small>
		</div>
		<div class="form-foot"><span></span><span class="actions"><button class="btn btn-primary" type="submit"><i class="ic ic-magnifier" aria-hidden="true"></i>Ask</button></span></div>
	</form>
</section>
<section class="block" id="ask-answers">
{eval $data_block = $data.answers}
{include components/block-head.tpl}
{if $data.has}
<div class="ask-results">
{foreach $data.hits as $hit}
	<article class="ask-hit">
		<p class="ask-meta"><span class="mono ask-path">{hit.path}:{hit.line}</span><span class="faint">ingested {hit.ingested_at}</span></p>
		<pre class="ask-text">{hit.text}</pre>
	</article>
{/foreach}
</div>
{else}<p class="dim">{data.none}</p>
{/if}
{if !$data.has && $data.indexed && $data.q !== ""}<form class="ask-build" method="post" action="{data.build}"><button class="btn" type="submit"><i class="ic ic-rotate" aria-hidden="true"></i>Rebuild the index</button></form>
{/if}
{if !$data.indexed}<form class="ask-build" method="post" action="{data.build}"><button class="btn btn-primary" type="submit"><i class="ic ic-rotate" aria-hidden="true"></i>{data.buildLabel}</button></form>
{/if}
</section>
