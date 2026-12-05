{eval $data_head = $data.head}
{include components/page-head.tpl}
<section class="block">
	<h3>Question</h3>
	<form class="form" method="get" action="{data.action}">
		<div class="field">
			<label for="ask-q">Question</label>
			<input id="ask-q" name="q" value="{data.q}" placeholder="where are artifacts stored" autofocus>
		</div>
		<div class="form-foot">
			<button class="btn btn-primary" type="submit">Ask</button>
		</div>
	</form>
</section>
<section class="block" id="ask-answers">
	<h3>Answers</h3>
{if $data.has}{foreach $data.hits as $hit}
	<article class="ask-hit">
		<p class="mono">{hit.path}:{hit.line} <span class="faint">ingested {hit.ingested_at}</span></p>
		<pre class="ask-text">{hit.text}</pre>
	</article>
{/foreach}{else}<p class="dim">{data.none}</p>{/if}
</section>
