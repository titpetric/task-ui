{if $data.spaces}
			<div class="workspace-picker">
				<details class="workspace-switch">
					<summary class="workspace-pick" title="Switch workspace" aria-label="Switch workspace">
						<i class="ic ic-{if $data.selected}{data.selected.icon}{else}folder{/if}" aria-hidden="true"></i>
						<span class="workspace-pick-text">
							<span class="workspace-pick-title" data-workspace-title>{if $data.selected}{data.selected.title}{else}{data.countLabel}{/if}</span>
{if $data.selected}
							<span class="workspace-pick-meta"><span data-workspace-projects>{data.selected.projectsLabel}</span>, <span data-workspace-folders>{data.selected.foldersLabel}</span></span>
{/if}
						</span>
						<i class="ic ic-chev chev" aria-hidden="true"></i>
					</summary>
					<div class="workspace-options" role="menu">
{foreach $data.spaces as $space}
						<a class="workspace-option{if $space.id == $data.current} selected{/if}" href="{base}{space.href}" role="menuitem"{if $space.id == $data.current} aria-current="true"{/if}>
							<i class="ic ic-{space.icon}" aria-hidden="true"></i>
							<span class="workspace-pick-text">
								<span class="workspace-pick-title">{space.title}</span>
								<span class="workspace-pick-meta">{space.projectsLabel}, {space.foldersLabel}</span>
							</span>
						</a>
{/foreach}
					</div>
				</details>
{if $chrome.path == "/" && $data.views}
				<nav class="workspace-views">
{foreach $data.views as $view}
					<a class="workspace-view{if $view.active} active{/if}" href="{view.href}">{view.title}</a>
{/foreach}
				</nav>
{if $chrome.workflows}{eval $data_workflows = $chrome.workflows}				<div class="flows workspace-flows">{include components/sidebar-workflows.tpl}				</div>
{/if}
{/if}
			</div>
{/if}
