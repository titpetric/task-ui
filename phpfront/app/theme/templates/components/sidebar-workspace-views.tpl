{if $chrome.path == "/" && $data.views}
			<nav class="workspace-views">
{foreach $data.views as $view}
				<a class="workspace-view{if $view.active} active{/if}" href="{view.href}">{view.title}</a>
{/foreach}
			</nav>
{if $chrome.workflows}{eval $data_workflows = $chrome.workflows}			<div class="flows workspace-flows">{include components/sidebar-workflows.tpl}			</div>
{/if}
{/if}
