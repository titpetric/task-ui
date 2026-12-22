{if $chrome.workspacePicker.current === ""}
			<nav class="folders">
{foreach $data as $group}
{if !$group.workspace}{eval $data_project = $group}{include components/sidebar-project.tpl}
{/if}
{else}
				<div class="empty">No folders yet. {if $chrome.can['project/edit'] && $chrome.workspace}<a href="{base}/w/{chrome.workspace}/settings/projects/new">Add a git repository</a>{else}Add a git repository in the workspace's settings{/if}. Put a folder with jobs under the root.</div>
{/foreach}
			</nav>
{/if}
