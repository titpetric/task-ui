{if $data.spaces}
			<div class="workspace-picker" data-workspace-picker data-workspace-here="{data.here}" data-workspace-current="{data.current}">
{if $data.multiple}
				<details class="workspace-switch">
					<summary class="workspace-pick" title="Switch workspace" aria-label="Switch workspace">
						<i class="ic ic-{data.selected.icon}" aria-hidden="true"></i>
						<span class="workspace-pick-text">
							<span class="workspace-pick-title" data-workspace-title>{data.selected.title}</span>
							<span class="workspace-pick-meta"><span data-workspace-projects>{data.selected.projectsLabel}</span>, <span data-workspace-folders>{data.selected.foldersLabel}</span></span>
						</span>
						<i class="ic ic-chev chev" aria-hidden="true"></i>
					</summary>
					<div class="workspace-options" role="menu">
{foreach $data.spaces as $space}
						<a class="workspace-option{if $space.id == $data.current} selected{/if}" href="{base}{space.href}" data-workspace-pick="{space.id}" data-workspace-title="{space.title}" data-workspace-projects="{space.projectsLabel}" data-workspace-folders="{space.foldersLabel}" role="menuitem"{if $space.id == $data.current} aria-current="true"{/if}>
							<i class="ic ic-{space.icon}" aria-hidden="true"></i>
							<span class="workspace-pick-text">
								<span class="workspace-pick-title">{space.title}</span>
								<span class="workspace-pick-meta">{space.projectsLabel}, {space.foldersLabel}</span>
							</span>
						</a>
{/foreach}
					</div>
				</details>
{else}
				<div class="workspace-pick single" title="{data.selected.title}">
					<i class="ic ic-{data.selected.icon}" aria-hidden="true"></i>
					<span class="workspace-pick-text">
						<span class="workspace-pick-title">{data.selected.title}</span>
						<span class="workspace-pick-meta">{data.selected.projectsLabel}, {data.selected.foldersLabel}</span>
					</span>
				</div>
{/if}
			</div>
{/if}
