<form class="form" data-api="{data_wsgen.api}" data-method="POST" data-next="{data_wsgen.next}">
{if $data_wsgen.dialog}	<h3 id="key-generate-title">Generate key</h3>
	<p>Generates an SSH key {data_wsgen.target} in {data_wsgen.dir}, named <span class="mono">{data_wsgen.prefix}_&lt;name&gt;_&lt;algorithm&gt;</span>.</p>
{/if}	<div class="field">
		<label for="wkg-name">Name</label>
		<input type="text" id="wkg-name" name="name" value="" autocomplete="off" placeholder="deploy">
		<small class="faint">Lower case letters, digits, dashes and underscores; empty is ssh.</small>
	</div>
	{eval $data_key_algo = ["prefix" => "wkg", "comment" => $data_wsgen.comment]}{include components/key-algo.tpl}
{eval $data_wsfoot = $data_wsgen.foot}{include components/ws-key-foot.tpl}</form>
