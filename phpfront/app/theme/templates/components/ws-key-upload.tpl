<form class="form" data-api="{data_wsup.api}" data-method="POST" data-next="{data_wsup.next}">
{if $data_wsup.dialog}	<h3 id="key-upload-title">Upload key</h3>
	<p>Saves a private key you already use as an SSH key {data_wsup.target}. The folder refuses a key it holds, under any name.</p>
{/if}	{eval $data_key_upload = ["prefix" => "wku", "rows" => $data_wsup.rows, "name" => true, "comment" => $data_wsup.comment]}{include components/key-upload-fields.tpl}
{eval $data_wsfoot = $data_wsup.foot}{include components/ws-key-foot.tpl}</form>
