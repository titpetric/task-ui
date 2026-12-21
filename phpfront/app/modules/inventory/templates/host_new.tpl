{eval $data_head = $data.head}
{include components/page-head.tpl}
<section class="block">
<form class="form" method="post" action="{data.action}">
	<div class="field">
		<label for="host-address">Destination</label>
		<input type="text" id="host-address" name="address" required spellcheck="false" placeholder="dev1 or 10.0.0.2">
		<small class="faint">The host name or IP address ssh connects to.</small>
	</div>
	<div class="field">
		<label for="host-user">SSH user</label>
		<input type="text" id="host-user" name="user" spellcheck="false" placeholder="debian or root">
		<small class="faint">The login task-ui tries first. Empty tries debian, then root.</small>
	</div>
	<div class="field">
		<label for="host-name">Name</label>
		<input type="text" id="host-name" name="name" spellcheck="false" placeholder="the destination">
		<small class="faint">What the pages call it. Empty is the destination.</small>
	</div>
	<div class="form-foot"><span></span><span class="actions"><button class="btn btn-primary" type="submit"><i class="ic ic-plus" aria-hidden="true"></i>Add the host</button></span></div>
</form>
</section>
