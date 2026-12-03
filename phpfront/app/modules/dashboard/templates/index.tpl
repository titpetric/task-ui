{eval $data_head = $data.head}
{include components/page-head.tpl}
{if $data.note}<div class="alert bad" role="alert"><b>{data.note.pipelines} {data.note.says} errors</b> in {foreach $data.note.workspaces as $i => $ws}{if $i}, {/if}<a href="{ws.href}">{ws.name}</a>{/foreach}. {data.note.lists} them.</div>
{/if}
<div data-processes-block>{eval $data_processes = $data.processes}{include processes.tpl}</div>
<nav class="dash-tabs" aria-label="Dashboard views">
{foreach $data.tabs as $tab}	<a class="dash-tab{if $tab.active} active{/if}" href="{tab.href}"{if $tab.active} aria-current="page"{/if}><i class="ic ic-{tab.icon}" aria-hidden="true"></i> {tab.label}</a>
{/foreach}</nav>
{if $data.tab === "users"}
{foreach $data.users as $user}
<section class="dash-group">
	<div class="block-head">
		<h3>{eval $data_user = $user.who}{include components/user.tpl}</h3>
		<span class="dash-stats" title="{user.stats.title}">24h <b>{user.stats.day}</b>{if $user.stats.day_bad}<span class="bad">/{user.stats.day_bad}</span>{/if} <span class="dash-sep">|</span> 7d <b>{user.stats.week}</b>{if $user.stats.week_bad}<span class="bad">/{user.stats.week_bad}</span>{/if}</span>
	</div>
{eval $data_rows = $user.runs}{include work-table.tpl}
</section>
{/foreach}
{else}
{foreach $data.workspaces as $ws}
<section class="dash-group">
	<div class="block-head">
		<h3><i class="ic ic-{ws.icon}" aria-hidden="true"></i> <a href="{ws.href}">{ws.title}</a></h3>
		<span class="dash-stats" title="{ws.stats.title}">24h <b>{ws.stats.day}</b>{if $ws.stats.day_bad}<span class="bad">/{ws.stats.day_bad}</span>{/if} <span class="dash-sep">|</span> 7d <b>{ws.stats.week}</b>{if $ws.stats.week_bad}<span class="bad">/{ws.stats.week_bad}</span>{/if}</span>
	</div>
{eval $data_rows = $ws.runs}{include work-table.tpl}
</section>
{/foreach}
{/if}
