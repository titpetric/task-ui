{eval $data_head = $data.head}
{include components/page-head.tpl}
{if $data.body}<article class="markdown-doc report-doc">{data.body|raw}</article>
{if $data.git.found}<p class="faint">Last change {data.git.when}: {data.git.subject}</p>
{/if}<p class="dim"><a href="{data.back}">All pages</a></p>
{else}<section class="block">
	<h3>Pages</h3>
{if $data.pages}<div class="table-wrap">
	<table class="table file-table col-hover">
		<thead><tr><th>Page</th><th class="num">Size</th><th class="hide-sm">Changed</th></tr></thead>
		<tbody>
{foreach $data.pages as $page}			<tr>
				<td class="key"><i class="ic ic-file" aria-hidden="true"></i> <a href="{page.href}">{page.name}</a></td>
				<td class="num nowrap">{page.size}</td>
				<td class="hide-sm nowrap" title="{page.stamp}">{page.ago}</td>
			</tr>
{/foreach}		</tbody>
	</table>
</div>{else}<p class="dim">{data.none}</p>{/if}
</section>
{/if}
