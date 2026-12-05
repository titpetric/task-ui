{eval $data_head = $data.head}
{include components/page-head.tpl}
{if $data.instance}<section class="block">
	<h3>What a workspace starts with</h3>
	<p class="dim">{data.instance|raw}</p>
	<div class="table-wrap">
	<table class="table">
		<thead><tr><th>File</th><th>What it holds</th></tr></thead>
		<tbody>
{foreach $data.defaults as $row}			<tr><td class="key mono">{row.name}</td><td class="desc">{row.note}</td></tr>
{/foreach}		</tbody>
	</table>
	</div>
</section>
{else}<section class="block">
	<h3>Prompt files <small>{data.note}</small></h3>
{if $data.files.rows}{eval $data_files = $data.files}{include components/file-table.tpl}{else}<p class="dim">{data.none}</p>{/if}
</section>
<section class="block">
	<h3>What the workspace starts with</h3>
	<div class="table-wrap">
	<table class="table">
		<thead><tr><th>File</th><th>What it holds</th></tr></thead>
		<tbody>
{foreach $data.layout as $row}			<tr><td class="key mono">{row.name}</td><td class="desc">{row.note}</td></tr>
{/foreach}		</tbody>
	</table>
	</div>
</section>
{/if}
