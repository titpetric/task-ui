			<nav class="folders">
{foreach $data as $group}
{if $group.workspace}{eval $data_workspace = $group}{include components/sidebar-workspace.tpl}
{else}{eval $data_project = $group}{if $chrome.workspacePicker.current && $chrome.workspacePicker.current !== "internal"}{eval $data_project["hidden"] = true}{/if}{include components/sidebar-project.tpl}
{/if}
{else}
				<div class="empty">No folders yet. {if $chrome.can['project/edit'] && $chrome.workspace}<a href="{base}/w/{chrome.workspace}/settings/projects/new">Add a git repository</a>{else}Add a git repository in the workspace's settings{/if}. Put a folder with jobs under the root.</div>
{/foreach}
				<div class="empty" data-workspace-empty{if $chrome.workspacePicker.selected && $chrome.workspacePicker.selected.projects > 0} hidden{/if}>No projects in this workspace.</div>
			</nav>
