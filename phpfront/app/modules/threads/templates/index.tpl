<div class="chat-shell">
	<aside class="chat-list">
		<div class="chat-list-top">
			<button type="button" class="btn btn-sm" data-new-thread title="Start a new thread"><i class="ic ic-plus" aria-hidden="true"></i> New thread</button>
		</div>
		{eval $data_filters = $data.filters}{include components/filters.tpl}

{if $data.chats && !$data.filtered}
		<h3 class="section-title">Chats</h3>
		<ol class="timeline">
{foreach $data.chats as $row}			{eval $data_row = $row}{include components/thread-row.tpl}
{/foreach}		</ol>
{/if}

		<h3 class="section-title">Threads</h3>
		<ol class="timeline" data-notes>
{foreach $data.rows as $row}			{eval $data_row = $row}{include components/thread-row.tpl}
{else}			{eval $data_empty = $data.empty}{include components/empty.tpl}
{/foreach}		</ol>
	</aside>

	<section class="chat-pane" data-thread-pane>
		<div class="conversation">
			<div class="chat-blank">
				<a class="conversation-back" href="{data.href}"><i class="ic ic-back" aria-hidden="true"></i> All threads</a>
				<h2>What should we work on?</h2>
				<p>Ask Claude in a folder, or start a thread for the people here. Every prompt and message stays here.</p>
				{eval $data_composer = $data.composer}{include components/composer.tpl}
			</div>
		</div>
	</section>
</div>
