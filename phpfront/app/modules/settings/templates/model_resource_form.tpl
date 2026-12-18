{eval $data_head = $data.head}
{include components/page-head.tpl}

<form class="form" data-api="{data.action}" data-method="{data.method}" data-next="{data.next}">
	<div class="field">
		<label for="mr-name">Name</label>
		<input type="text" id="mr-name" name="name" value="{data.name}" required spellcheck="false" autocomplete="off" autofocus>
		<small class="faint">The name combos and agent pickers show for this endpoint.</small>
	</div>
	<div class="field">
		<label for="mr-provider">Provider</label>
		<select id="mr-provider" name="provider">
{foreach $data.providers as $option}			<option value="{option.value}"{if $option.selected} selected{/if}>{option.label}</option>
{/foreach}		</select>
		<small class="faint">Anthropic and OpenRouter may omit the base URL; the others need one.</small>
	</div>
	<div class="field">
		<label for="mr-base">Base URL</label>
		<input type="text" id="mr-base" name="base_url" value="{data.base_url}" placeholder="https://openrouter.ai/api" spellcheck="false" autocomplete="off">
		<small class="faint">Empty takes the provider's own address where it has one.</small>
	</div>
	<div class="field">
		<label for="mr-model">Model</label>
		<div class="model-picker" data-model-picker data-probe="/api/model-resources/probe" data-id="{data.id}">
			<input type="search" id="mr-model" name="model" value="{data.model}" list="mr-models" placeholder="Search or type a model ID" spellcheck="false" autocomplete="off">
			<button type="button" class="btn" data-model-load><i class="ic ic-magnifier" aria-hidden="true"></i>Find models</button>
			<datalist id="mr-models" data-model-list></datalist>
		</div>
		<small class="faint" data-model-status>Type a model ID, or fetch the endpoint's models after filling in its provider, base URL and key.</small>
	</div>
	<div class="field">
		<label for="mr-key">API key <span class="faint">{data.key_hint}</span></label>
		<input type="password" id="mr-key" name="api_key" autocomplete="new-password" placeholder="{data.key_placeholder}" spellcheck="false">
		<small class="faint">Stored encrypted for this resource and sent to the endpoint as its token.</small>
	</div>
{if $data.has_key}	<div class="field">
		<label class="check"><input type="checkbox" name="clear_key"> Remove the stored key</label>
	</div>
{/if}	<div class="field">
		<label class="check"><input type="checkbox" name="default_resource"{if $data.default_resource} checked{/if}> Default resource</label>
		<small class="faint">One resource holds this flag at a time.</small>
	</div>
	<div class="form-foot">
		<a class="btn" href="{data.cancel}">Cancel</a>
		<button class="btn btn-primary" type="submit">{data.submit}</button>
	</div>
</form>
{if $data.trail}{eval $data_trail = $data.trail}{include components/setup-trail.tpl}{/if}
