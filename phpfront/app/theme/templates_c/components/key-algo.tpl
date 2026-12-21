<?php $_v=&$this->vars;?>
	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_algo']['prefix'], ENT_QUOTES);?>
-algo">Algorithm</label>
		<select id="<?php echo htmlspecialchars($_v['data_key_algo']['prefix'], ENT_QUOTES);?>
-algo" name="algo" data-key-algo>
			<option value="ed25519" selected>ed25519</option>
			<option value="ecdsa" data-bits="256">ECDSA P-256</option>
			<option value="ecdsa" data-bits="384">ECDSA P-384</option>
			<option value="ecdsa" data-bits="521">ECDSA P-521</option>
			<option value="rsa" data-bits="2048">RSA 2048</option>
			<option value="rsa" data-bits="3072">RSA 3072</option>
			<option value="rsa" data-bits="4096">RSA 4096</option>
		</select>
		<input type="hidden" name="bits" value="0" data-type="int">
	</div>
	<div class="field">
		<label for="<?php echo htmlspecialchars($_v['data_key_algo']['prefix'], ENT_QUOTES);?>
-comment">Comment</label>
		<input type="text" id="<?php echo htmlspecialchars($_v['data_key_algo']['prefix'], ENT_QUOTES);?>
-comment" name="comment" value="<?php echo htmlspecialchars($_v['data_key_algo']['comment'], ENT_QUOTES);?>
">
	</div>
