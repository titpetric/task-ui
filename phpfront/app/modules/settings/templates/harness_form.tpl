{eval $data_head = $data.head}
{include components/page-head.tpl}

<form class="form" data-api="{data.action}" data-method="{data.method}" data-next="{data.next}">
{if $data.editing}	<div class="field">
		<span class="label">ID</span>
		<div class="mono">{data.id}</div>
		<small class="faint">The ID is fixed; an agent profile names the harness by it.</small>
	</div>
{else}	<div class="field">
		<label for="h-id">ID</label>
		<input type="text" id="h-id" name="id" value="{data.id}" pattern="[a-z0-9][a-z0-9-]{0,31}" spellcheck="false" autocomplete="off" required>
		<small class="faint">Lowercase letters, digits and dashes; an agent profile names the harness by it.</small>
	</div>
{/if}	<div class="field">
		<label class="check"><input type="checkbox" name="enabled"{if $data.enabled} checked{/if}> Enabled</label>
		<small class="faint">Off keeps the definition, greys it out here and leaves it out of profiles and built-ins.</small>
	</div>
	<div class="field">
		<label for="h-name">Name</label>
		<input type="text" id="h-name" name="name" value="{data.name}" required spellcheck="false" autocomplete="off">
	</div>
	<div class="field">
		<label for="h-command">Command</label>
		<input type="text" id="h-command" name="command" value="{data.command}" required placeholder="opencode" spellcheck="false" autocomplete="off">
		<small class="faint">The executable task-ui starts, found on the run's PATH.</small>
	</div>
	<div class="field">
		<label for="h-args">Arguments <span class="faint">comma separated</span></label>
		<input type="text" id="h-args" name="args" value="{data.args}" data-type="list" placeholder="run, {prompt}" spellcheck="false" autocomplete="off">
		<small class="faint">Use <code>{prompt}</code> for the task, <code>{system}</code> for system instructions, <code>{model}</code> for the model and <code>{dir}</code> for the working directory. Without <code>{prompt}</code>, the task goes to stdin.</small>
	</div>
	<div class="field">
		<label for="h-start-args">Start session arguments <span class="faint">comma separated</span></label>
		<input type="text" id="h-start-args" name="start_args" value="{data.start_args}" data-type="list" placeholder="--session-id, {session}" spellcheck="false" autocomplete="off">
		<small class="faint">Appended when a thread starts its named session. <code>{session}</code> is the session ID and <code>{thread}</code> the thread ID.</small>
	</div>
	<div class="field">
		<label for="h-resume-args">Resume session arguments <span class="faint">comma separated</span></label>
		<input type="text" id="h-resume-args" name="resume_args" value="{data.resume_args}" data-type="list" placeholder="--resume, {session}" spellcheck="false" autocomplete="off">
		<small class="faint">Appended when a thread continues its named session, with <code>{session}</code> and <code>{thread}</code>.</small>
	</div>
	<div class="field">
		<label for="h-install">Install command <span class="faint">optional</span></label>
		<input type="text" id="h-install" name="install" value="{data.install}" placeholder="npm install -g opencode-ai" spellcheck="false" autocomplete="off">
		<small class="faint">Run by the Install action on the Harnesses page as the task-ui process.</small>
	</div>
	<div class="field">
		<label for="h-description">Description <span class="faint">optional</span></label>
		<input type="text" id="h-description" name="description" value="{data.description}" autocomplete="off">
	</div>
	<div class="form-foot">
		<a class="btn" href="{data.cancel}">Cancel</a>
		<button class="btn btn-primary" type="submit">{data.submit}</button>
	</div>
</form>
