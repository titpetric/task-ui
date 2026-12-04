{if $data_action.children}<details class="pipeline-group">
	<summary class="pipeline-item group">{data_action.label}</summary>
	<div class="pipeline-group-menu">
{foreach $data_action.children as $action}		<a class="{action.class}" href="{action.href}" role="menuitem">{action.label}</a>
{/foreach}	</div>
</details>
{else}<a class="{data_action.class}" href="{data_action.href}" role="menuitem">{data_action.label}</a>
{/if}