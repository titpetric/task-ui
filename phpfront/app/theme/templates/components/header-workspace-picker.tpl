{if $data.spaces}
		<div class="workspace-picker" data-workspace-picker>
{if $data.selected}
			<a class="workspace-pick workspace-home" href="{base}{data.selected.href}" title="{data.selected.title} dashboard">
				<span class="workspace-pick-text">
					<span class="workspace-pick-title" data-workspace-title>{data.selected.title}</span>
				</span>
			</a>
{/if}
			<details class="workspace-switch{if !$data.selected} workspace-switch-none{/if}">
{if $data.selected}
				<summary class="workspace-toggle" title="Switch workspace" aria-label="Switch workspace" aria-haspopup="menu"><span class="workspace-arrow"><svg class="workspace-chev" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.5 6 8 10.5 12.5 6"/></svg></span></summary>
{else}
				<summary class="workspace-pick workspace-pick-none workspace-toggle workspace-toggle-none" title="{data.countLabel}" aria-label="Switch workspace" aria-haspopup="menu">
					<span class="workspace-pick-text">
						<span class="workspace-pick-title workspace-pick-count" data-workspace-title>{data.countLabel}</span>
					</span>
					<span class="workspace-arrow"><svg class="workspace-chev" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.5 6 8 10.5 12.5 6"/></svg></span>
				</summary>
{/if}
				<div class="workspace-options" role="menu">
{foreach $data.spaces as $space}
					<a class="workspace-option{if $space.id == $data.current} selected{/if}" href="{base}{space.href}" role="menuitem"{if $space.id == $data.current} aria-current="true"{/if}>
						<i class="ic ic-{space.icon}" aria-hidden="true"></i>
						<span class="workspace-pick-text">
							<span class="workspace-pick-title">{space.title}</span>
						</span>
					</a>
{/foreach}
				</div>
			</details>
		</div>
{/if}
