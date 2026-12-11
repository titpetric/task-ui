<li class="{data_message.className}" id="note-{data_message.id}" data-run-id="{data_message.run}">
	<header>
		<span class="author">{eval $data_user = $data_message.author}{include components/user.tpl}</span>
		<span class="faint" title="{data_message.stamp}">{data_message.ago}</span>
		{if $data_message.agent}			<span class="badge agent" title="The agent's answer">agent</span>
{/if}{if $data_message.state}			<span class="badge note-state {data_message.state}">{data_message.state}</span>
{/if}{if $data_message.run}			<a class="faint mono" href="{base}/runs/{data_message.run}" title="The run this message comes from">run {data_message.short}</a>
{if $data_message.state === "failed"}{if $data_message.can_rerun && !$data_message.can_restart}			<button class="btn btn-xs" type="button" data-rerun="{data_message.run}" title="Run this question again">Rerun</button>
{/if}{else}{if !$data_message.working && $data_message.can_rerun}			<button class="btn-icon" type="button" data-rerun="{data_message.run}" title="Run this question again" aria-label="Run this question again"><i class="ic ic-rotate" aria-hidden="true"></i></button>
{/if}{/if}{/if}{if $data_message.can_continue}			<button class="btn btn-xs" type="button" data-restart="{data_message.continue_id}" data-confirm="Continue the thread? The failed answer is removed and your reply is asked again." data-confirm-ok="Continue" title="Continue: ask your reply again after the failed turn"><i class="ic ic-rotate" aria-hidden="true"></i> Continue</button>
{/if}{if $data_message.can_restart}{if $data_message.state === "failed"}			<button class="btn btn-xs" type="button" data-restart="{data_message.id}" data-confirm="Resume the turn? Its failed answer is removed and the question it answered is asked again." data-confirm-ok="Resume" title="Resume the turn"><i class="ic ic-rotate" aria-hidden="true"></i> Resume</button>
{else}			<button class="btn-icon" type="button" data-restart="{data_message.id}" data-confirm="Restart from this reply? It and every message after it are removed, and the question is asked again." data-confirm-ok="Restart" title="Restart from this reply" aria-label="Restart from this reply"><i class="ic ic-rotate" aria-hidden="true"></i></button>
{/if}{/if}	</header>
{if $data_message.body}	<div class="said-body prose">{data_message.body|raw}</div>
{/if}{if $data_message.working}{eval $data_working = $data_message.working_view}{include components/working.tpl}
{else}{if $data_message.agent}{foreach $data_message.work as $run}{eval $data_work = $run}{include components/work.tpl}
{/foreach}{/if}{/if}{if $data_message.audio}	<audio class="said-audio" controls preload="none" src="{data_message.audio}"></audio>
{/if}</li>
