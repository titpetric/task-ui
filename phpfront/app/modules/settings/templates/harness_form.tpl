{eval $data_head = $data.head}
{include components/page-head.tpl}

<form class="form" data-api="{data.action}" data-method="{data.method}" data-next="{data.next}">
	<div class="field">
		<label for="h-id">ID</label>
		<input type="text" id="h-id" name="id" value="{data.id}" pattern="[a-z0-9][a-z0-9-]{0,31}" spellcheck="false" autocomplete="off" required{if $data.editing} readonly{/if}>
		<small class="faint">Lowercase letters, digits and dashes; a combo and an agent profile name the harness by it.</small>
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
{if $data.trail}{eval $data_trail = $data.trail}{include components/setup-trail.tpl}{/if}
