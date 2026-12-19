{eval $data_head = $data.head}
{include components/page-head.tpl}
<section class="block">
{eval $data_block = $data.question}
{include components/block-head.tpl}
	<form class="form ask-form" method="get" action="{data.action}">
		<div class="field">
			{eval $data_markdown = $data.editor}{include components/editor.tpl}
			<small class="faint">{data.note}</small>
		</div>
		<div class="form-foot"><span></span><span class="actions"><button class="btn btn-primary" type="submit"><i class="ic ic-magnifier" aria-hidden="true"></i>Ask</button></span></div>
	</form>
</section>
{if $data.answered}<section class="block" id="ask-answer">
{eval $data_block = $data.answerblock}
{include components/block-head.tpl}
{if $data.error}<p class="dim">{data.error}</p>
{/if}{if $data.answer}<div class="ask-answer prose">{data.answer|raw}</div>
{/if}</section>
{/if}
<section class="block" id="ask-answers">
{eval $data_block = $data.answers}
{include components/block-head.tpl}
{if $data.scope}<p class="faint ask-scope">{data.scope}</p>
{/if}{if $data.has}
<div class="ask-results">
{foreach $data.hits as $hit}
	<article class="ask-hit">
		<p class="ask-meta">
			<span class="ask-where"><a class="mono ask-path" href="{hit.href}" data-file="{hit.rel}">{hit.rel}:{hit.lines}</a>{if $hit.project} <span class="badge">{hit.project}</span>{/if} <span class="faint">{hit.workspace}</span></span>
			<span class="faint">ingested {hit.ingested_at}</span>
		</p>
		<div class="ask-text prose">{hit.html|raw}</div>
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
{if $data.composer}
<section class="block" id="ask-prompt">
{eval $data_block = $data.prompt}
{include components/block-head.tpl}
	{eval $data_composer = $data.composer}{include components/composer.tpl}
</section>
{/if}
