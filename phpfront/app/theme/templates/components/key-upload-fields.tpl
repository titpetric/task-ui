	<div class="field">
		<label for="{data_key_upload.prefix}-file">Private key file</label>
		<input type="file" id="{data_key_upload.prefix}-file" data-read-into="{data_key_upload.prefix}-content">
	</div>
	<div class="field">
		<label for="{data_key_upload.prefix}-content">Or paste the private key</label>
		<textarea id="{data_key_upload.prefix}-content" name="content" rows="{data_key_upload.rows}" spellcheck="false" autocomplete="off" placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" required></textarea>
	</div>
{if $data_key_upload.name}	<div class="field">
		<label for="{data_key_upload.prefix}-name">Name</label>
		<input type="text" id="{data_key_upload.prefix}-name" name="name" value="" autocomplete="off" placeholder="deploy">
		<small class="faint">Lower case letters, digits, dashes and underscores; empty is ssh.</small>
	</div>
{/if}	<div class="field">
		<label for="{data_key_upload.prefix}-comment">Comment</label>
		<input type="text" id="{data_key_upload.prefix}-comment" name="comment" value="{data_key_upload.comment}">
	</div>
