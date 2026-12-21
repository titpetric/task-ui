{eval $data_head = $data.head}
{include components/page-head.tpl}
<form class="form" data-api="{data.api}" data-method="PUT" data-next="{data.saved}">{eval $data_whofield = $data.who}{include components/key-policies.tpl}
	<div class="field">
		<label class="check"><input type="checkbox" name="git"{if $data.git} checked{/if}> git pulls and clones with this key</label>
		<small class="faint">One key at a time; the remotes trust its public half.</small>
	</div>
	{eval $data_foot = ["cancel" => $data.cancel, "dialog" => false, "small" => false, "submit" => "Save"]}{include components/form-foot.tpl}
</form>
{if $data.trail}{eval $data_trail = $data.trail}{include components/setup-trail.tpl}{/if}
