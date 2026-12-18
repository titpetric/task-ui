{if $data.spaces}
		<div class="workspace-picker" data-workspace-picker>
{if $data.selected}
			<a class="workspace-pick workspace-home" href="{base}{data.selected.href}" title="{data.selected.title} dashboard">
				<i class="ic ic-{data.selected.icon}" aria-hidden="true"></i>
				<span class="workspace-pick-text">
					<span class="workspace-pick-title" data-workspace-title>{data.selected.title}</span>
					<span class="workspace-pick-meta"><span data-workspace-projects>{data.selected.projectsLabel}</span>, <span data-workspace-folders>{data.selected.foldersLabel}</span></span>
				</span>
			</a>
{else}
			<span class="workspace-pick workspace-pick-none" title="{data.countLabel}">
				<i class="ic ic-folder" aria-hidden="true"></i>
				<span class="workspace-pick-text">
					<span class="workspace-pick-title" data-workspace-title>{data.countLabel}</span>
				</span>
			</span>
{/if}
			<details class="workspace-switch">
				<summary class="workspace-toggle" title="Switch workspace" aria-label="Switch workspace" aria-haspopup="menu"><i class="ic ic-chev chev" aria-hidden="true"></i></summary>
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
		</div>
{/if}
