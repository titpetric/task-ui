{if $data.workspace && $data.can['workspace/view']}
		<form class="askbar" method="get" action="{data.base}/w/{data.workspace}/ask" role="search">
			<input id="askbar-q" class="askbar-input" type="search" name="q" placeholder="Ask this workspace" aria-label="Ask this workspace" aria-controls="askbar-results" autocomplete="off" hx-get="{data.base}/w/{data.workspace}/ask" hx-trigger="input changed delay:250ms, search" hx-target="#askbar-results" hx-swap="innerHTML" hx-sync="this:replace">
			<div id="askbar-results" class="askbar-results" aria-live="polite"></div>
		</form>
{/if}
