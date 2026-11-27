<?php $_v=&$this->vars;?>
<section class="login setup">
	<h2>Set up task-ui</h2>
	<p>The instance starts with the user <code>admin</code> and the password <code>admin</code>. Choose the user that replaces it: the new user is an admin, and the default one is removed.</p>
	<?php if($_v['data']['error']){?>
<div class="alert bad" role="alert"><?php echo htmlspecialchars($_v['data']['error'], ENT_QUOTES);?>
</div><?php }?>
	<form method="post" action="/setup">
		<div class="field">
			<label for="username">Username</label>
			<input type="text" name="username" id="username" pattern="<?php echo htmlspecialchars($_v['data']['pattern'], ENT_QUOTES);?>
" autocomplete="username" autofocus required>
		</div>
		<div class="field">
			<label for="password">Password</label>
			<input type="password" name="password" id="password" minlength="8" autocomplete="new-password" required>
		</div>
		<div class="field">
			<label for="confirm">Password again</label>
			<input type="password" name="confirm" id="confirm" minlength="8" autocomplete="new-password" required>
		</div>
		<button type="submit">Create the admin</button>
	</form>
</section>
