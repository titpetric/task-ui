<?php $_v=&$this->vars;?>
	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-file">Private key file</label>
		<input type="file" id="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-file" data-read-into="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-content">
	</div>
	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-content">Or paste the private key</label>
		<textarea id="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-content" name="content" rows="<?php echo htmlspecialchars($_v['data_key_upload']['rows'], ENT_QUOTES);?>
" spellcheck="false" autocomplete="off" placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" required></textarea>
	</div>
<?php if($_v['data_key_upload']['name']){?>
	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-name">Name</label>
		<input type="text" id="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-name" name="name" value="" autocomplete="off" placeholder="deploy">
		<small class="faint">Lower case letters, digits, dashes and underscores; empty is ssh.</small>
	</div>
<?php }?>	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-comment">Comment</label>
		<input type="text" id="<?php echo htmlspecialchars($_v['data_key_upload']['prefix'], ENT_QUOTES);?>
-comment" name="comment" value="<?php echo htmlspecialchars($_v['data_key_upload']['comment'], ENT_QUOTES);?>
">
	</div>
