{eval $data_head = $data.head}
{include components/page-head.tpl}

<form class="form" data-api="/api/keys/upload" data-method="POST" data-next="/settings/keys?notice=Key+uploaded">{eval $data_keyname = $data.name}{include components/key-name.tpl}
{eval $data_key_upload = ["prefix" => "up", "rows" => 10, "name" => false, "comment" => "task-ui"]}{include components/key-upload-fields.tpl}
	{include components/key-purpose.tpl}
	{eval $data_whofield = $data.who}{include components/key-policies.tpl}
	{eval $data_foot = ["cancel" => $data.cancel, "dialog" => false, "small" => false, "submit" => "Add key"]}{include components/form-foot.tpl}
</form>
{if $data.trail}{eval $data_trail = $data.trail}{include components/setup-trail.tpl}{/if}
