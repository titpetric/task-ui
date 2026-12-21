{eval $data_head = $data.head}
{include components/page-head.tpl}
{if $data.findings}{eval $data_findings = $data.findings}{include components/pipeline-alert.tpl}
{/if}{if $data.git}{eval $data_git = $data.git}{include components/git-line.tpl}
{/if}{if $data.error}<div class="alert bad"><b>Could not read a source.</b> {data.error}</div>
{/if}{if $data.graphs}<section class="block folder-graphs">
	<h3>Pipelines <small>every pipeline file, its targets, and what each target invokes</small></h3>
{foreach $data.graphs as $graph}	<div class="dag" data-graph='{graph.json|raw}'>
		<div class="dag-head"><span class="badge">{graph.label}</span> <span class="faint">{graph.file}</span></div>
		<svg class="dag-svg" role="img" aria-label="Pipelines of {graph.label}"></svg>
{if $graph.files}		<nav class="dag-actions" aria-label="Workflows">
{foreach $graph.files as $file}			<details class="pipeline">
				<summary class="pipeline-actions" title="{file.title}">
					<b class="pipeline-name">{file.name}</b>
{foreach $file.shown as $action}					<span class="pipeline-sep">|</span><span class="{action.css}">{action.label}</span>
{/foreach}{if $file.more}					<span class="pipeline-sep">|</span><span class="pipeline-more" title="More actions">[...]</span>
{/if}				</summary>
				<div class="pipeline-menu" role="menu">
{foreach $file.shown as $action}{eval $data_action = $action}{include components/pipeline-action.tpl}{/foreach}{foreach $file.more as $action}{eval $data_action = $action}{include components/pipeline-action.tpl}{/foreach}				</div>
			</details>
{/foreach}		</nav>
{/if}	</div>
{/foreach}</section>
{/if}{if $data.control}<section class="block" data-live>
	<h3>Jobs <small>a row per job source, then files, skills and terminals</small></h3>
{eval $data_control = $data.control}{include components/control-table.tpl}</section>
{/if}{if $data.nothing}<div class="alert">task-ui found nothing to run in this folder: no pipeline file, Makefile, package scripts or scripts folder.</div>
{/if}{if $data.prompt}{eval $data_prompt = $data.prompt}{include components/prompt.tpl}
{/if}{if $data.files}<section class="block">
{eval $data_block = $data.files.block}{include components/block-head.tpl}
{eval $data_files = $data.files.panel}{include components/file-table.tpl}</section>
{/if}{if $data.home}<section class="block folder-home" id="home">
	<h3>Home <small>{data.home.note}</small></h3>
{eval $data_files = $data.home.panel}{include components/file-table.tpl}</section>
{/if}{if $data.readme}<section class="block folder-readme">
	<h3>README</h3>
	<article class="markdown folder-readme-doc">{data.readme.html|raw}</article>
</section>
{/if}{if $data.detail}<div class="grid-2">
<section class="block">
	<h3>Folder</h3>
	<div class="table-wrap">
	<table class="table table-kv">
		<tbody>
			<tr><th>Path</th><td><i class="ic ic-folder" aria-hidden="true"></i> {data.detail.path}</td></tr>
{foreach $data.detail.sources as $source}			<tr><th>{source.kind}</th><td><i class="ic ic-file" aria-hidden="true"></i> {source.file}{if $source.command} <span class="dim">runs with</span> <code>{source.command} &lt;target&gt;</code>{/if}{if $source.shows}{eval $data_source = $source.shows}{include components/show-source.tpl}{/if}</td></tr>
{/foreach}{if $data.detail.checkout}			<tr><th>Source</th><td><div class="mono-break">{data.detail.checkout.remote}</div><div class="dim">{data.detail.checkout.branch} <span class="faint">{data.detail.checkout.commit}</span> {data.detail.checkout.subject}{if $data.detail.checkout.ago} <span class="faint">{data.detail.checkout.ago}</span>{/if}</div><div class="faint">pulled before every run</div></td></tr>
{/if}{if $data.detail.space}			<tr><th>Checkout size</th><td>{eval $data_space = $data.detail.space}{include components/space.tpl}			</td></tr>
{/if}			<tr><th>Who can run</th><td>{data.detail.who}</td></tr>
			<tr><th>Hours</th><td>{eval $data_hours = $data.detail.hours}{include components/hours.tpl}</td></tr>
{if $data.detail.includes}			<tr><th>Includes</th><td>{foreach $data.detail.includes as $read}<div><i class="ic ic-file" aria-hidden="true"></i> {read.file}{eval $data_source = $read.shows}{include components/show-source.tpl}</div>{/foreach}</td></tr>
{/if}			<tr><th>Scheduled</th><td>{if $data.detail.count}{data.detail.count} <a href="{data.detail.page}">{data.detail.schedules}</a>{else}<span class="faint">none</span>, <a href="{data.detail.page}">add one</a>{/if}</td></tr>
		</tbody>
	</table>
	</div>
</section>
</div>
{/if}
