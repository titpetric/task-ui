<?php $_v=&$this->vars;?>
	<dialog class="confirm" id="workflow-input-dialog" aria-labelledby="workflow-input-title">
		<form method="dialog" data-workflow-input>
			<h3 id="workflow-input-title">Run</h3>
			<p>Optional input for the workflow's prompt. Claude reads it after the prompt, under the line <code>Input:</code>.</p>
			<textarea name="input" rows="3" spellcheck="false" aria-label="Input for the prompt"></textarea>
			<div class="form-foot">
				<button type="button" class="btn btn-sm" data-workflow-input-cancel>Cancel</button>
				<button type="submit" class="btn btn-primary btn-sm">Run</button>
			</div>
		</form>
	</dialog>
	<dialog class="confirm" id="confirm-dialog" aria-labelledby="confirm-title">
		<h3 id="confirm-title">Are you sure?</h3>
		<p id="confirm-text"></p>
		<div class="field" id="confirm-phrase-field" hidden>
			<label for="confirm-phrase">Type <span class="mono" id="confirm-phrase-text"></span> to go ahead</label>
			<input type="text" id="confirm-phrase" autocomplete="off" spellcheck="false">
		</div>
		<div class="form-foot">
			<button type="button" class="btn btn-sm" id="confirm-cancel">Cancel</button>
			<button type="button" class="btn btn-sm btn-danger" id="confirm-ok">Delete</button>
		</div>
	</dialog>
	<dialog class="confirm" id="file-dialog" aria-labelledby="file-dialog-title">
		<form id="file-dialog-form">
			<h3 id="file-dialog-title">New file</h3>
			<div class="field" id="file-dialog-file-field" hidden>
				<label for="file-dialog-file">File</label>
				<input type="file" id="file-dialog-file">
			</div>
			<div class="field" id="file-dialog-name-field">
				<label for="file-dialog-name">Name</label>
				<input type="text" id="file-dialog-name" autocomplete="off" spellcheck="false">
			</div>
			<div class="field" id="file-dialog-message-field" hidden>
				<label for="file-dialog-message">Commit message</label>
				<input type="text" id="file-dialog-message" maxlength="200" autocomplete="off">
			</div>
			<p class="form-error" id="file-dialog-error" role="alert" hidden></p>
			<div class="form-foot">
				<button type="button" class="btn btn-sm" id="file-dialog-cancel">Cancel</button>
				<button type="submit" class="btn btn-primary btn-sm" id="file-dialog-ok">Create</button>
			</div>
		</form>
	</dialog>
