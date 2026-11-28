{if $data.spaces}			<nav class="workspaces" aria-label="Workspaces">
				<h3 class="section-title">Workspaces</h3>
{foreach $data.spaces as $space}
				<a class="workspace-choice" href="{base}{space.href}">
					<i class="ic ic-{space.icon}" aria-hidden="true"></i>
					<span class="workspace-pick-text">
						<span class="workspace-pick-title">{space.title}</span>
						<span class="workspace-pick-meta">{space.projectsLabel}, {space.foldersLabel}</span>
					</span>
				</a>
{/foreach}			</nav>
{/if}
