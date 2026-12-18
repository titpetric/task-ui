{eval $data_head = $data.head}
{include components/page-head.tpl}

<form class="form" data-api="{data.action}" data-method="{data.method}" data-next="{data.next}">
	<div class="field">
		<label for="mc-name">Name</label>
		<input type="text" id="mc-name" name="name" value="{data.name}" required spellcheck="false" autocomplete="off" autofocus>
		<small class="faint">The name the agent profile's Combo picker shows.</small>
	</div>
	<div class="field">
		<label for="mc-harness">Harness</label>
		<select id="mc-harness" name="harness">
{foreach $data.harnesses as $option}			<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}		</select>
		<small class="faint">The agent CLI the combo runs.</small>
	</div>
	<div class="field">
		<label for="mc-model">Model resource</label>
		<select id="mc-model" name="model_id" required>
			<option value=""{if !$data.model_id} selected{/if}>Choose a model resource</option>
{foreach $data.models as $option}			<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}		</select>
		<small class="faint">The endpoint and key the combo uses.</small>
	</div>
	<div class="field">
		<label class="check"><input type="checkbox" name="default_combo"{if $data.default_combo} checked{/if}> Default combo</label>
		<small class="faint">One combo holds this flag at a time.</small>
	</div>
	<div class="form-foot">
		<a class="btn" href="{data.cancel}">Cancel</a>
		<button class="btn btn-primary" type="submit">{data.submit}</button>
	</div>
</form>
{if $data.trail}{eval $data_trail = $data.trail}{include components/setup-trail.tpl}{/if}
